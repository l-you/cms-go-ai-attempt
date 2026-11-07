# GraphQL, identity, and authorization

This document defines stable interface rules and security boundaries. Schema details are created
after approval, but implementations must preserve these contracts.

## Endpoint ownership

- `POST /graphql`: GraphQL queries and mutations.
- `GET /graphql`: disabled in production except an explicitly approved persisted-query mode.
- `GET /health/live`: process liveness only.
- `GET /health/ready`: database and schema readiness.
- `/admin/*`: embedded static export.
- `/auth/*`: reverse-proxied Ory Kratos **public** self-service API.
- Ory Admin API: private network only; never routed by `cms-api`.

GraphQL introspection is enabled in development and CI. Production access is owner-only or
disabled according to deployment configuration. GraphiQL is never served publicly.

## Schema ownership

Schema-first gqlgen files are hand-authored public contracts. gqlgen output is isolated under
transport packages and regenerated deterministically. Domain packages never expose generated
types.

The schema uses explicit nouns and operations, not Payload-style generic CRUD names. Public and
administration query roots are grouped clearly, for example `publicPostBySlug` and `adminPost`.

## Scalars and identifiers

- IDs use a UUID scalar and are never exposed as database integers.
- Timestamps use RFC 3339 with UTC normalization.
- Locale uses a GraphQL enum matching the seeded locale registry.
- Closed states use GraphQL enums mapped explicitly to domain numeric values.
- `PostKind` is a read/filter enum mapped to stored `smallint` values. Content-edit inputs do not
  accept it; the application derives it from each translation's validated content.
- URLs and Markdown are validated custom scalars only when the scalar adds real validation;
  otherwise input objects carry field-specific errors.

## Pagination and filtering

Connections use opaque base64url cursors containing a version, sort value, and UUID. Cursors are
signed or validated strictly and cannot inject arbitrary SQL order expressions.

Default page size is 20; maximum is 100. Every list has a fixed set of typed sort and filter
fields. Empty, negative, oversized, or unknown pagination input is rejected before storage calls.

Ordering is total and stable. ID is always the final tie-breaker.

## Mutation contract

Every mutation includes:

- `commandId: UUID!` for durable idempotency;
- expected global and/or translation revision IDs for every pointer it may move;
- expected scope-local row versions for immediate metadata updates/restores;
- one bounded typed input object;
- a typed result union.

The idempotency record is claimed in the same transaction as local effects. A repeated identical
request returns the original stable result. Reusing a command ID with different normalized input
returns `CommandConflict`.

Author creation requires `EditContent` and an active persisted actor. The application
rechecks the locked actor before looking up a scoped receipt. It returns the original
author and initial revision IDs for the same fingerprint, or `CommandConflict` if the
input differs. Commit failure returns no receipt. The restricted PostgreSQL adapter commits
the author, snapshots, receipt, audit and search together.

`createAuthor` takes one explicit initial locale and a typed profile. Its result is
`AuthorCreated`, `AuthorCreationInvalidInput`, `AuthorCreationRejected` or `CommandConflict`.
The accepted result identifies the author and both initial revisions. Rejections identify
unauthenticated or forbidden access, an occupied slug, or an unavailable reference.
The operation uses the standard exact-origin check and local write deadline.

The author-create fingerprint is SHA-256 over `cms.author.create/v1` and a zero byte,
then the binary linked user and avatar UUIDs. An absent avatar is the zero UUID.
The normalized slug, exact locale and name are UTF-8 byte strings prefixed by their
unsigned varint lengths. A one-byte biography presence marker distinguishes absent
from present, followed by the same length-prefixed encoding when present. The actor
and command ID scope the receipt separately.

For an existing author translation, edit and restore commands bind the author UUID, exact
locale, expected revision UUID and expected positive row version. Edit carries validated
name and optional biography. Restore identifies an immutable source revision by UUID. Adding
a locale binds the same text fields as edit and requires an absent exact-locale head on a live
author. Its first accepted version is 1.
The SHA-256 fingerprint starts with `cms.author.translation/v1` and a zero byte, followed
by the action byte (1 edit, 2 restore, 3 add), raw author and expected revision UUIDs, Go signed
varint version, and length-prefixed locale. Add encodes a zero UUID and version 0. Add and edit
append the length-prefixed name, a biography presence byte and the length-prefixed biography
when present. Restore appends
the raw source revision UUID. Text lengths use unsigned varint byte counts. The separate
client command UUID scopes the receipt and is excluded from the hash.

The application requires `EditContent` and rechecks the locked persisted actor before reading
any receipt. Add, edit and restore share one author-translation command scope. An identical replay
returns the original receipt before inspecting the current head. A new command locks the owning
author before reading the translation and rejects a stale UUID or version with the current
head only. The port must resolve restore sources in that same author and locale and commit the
snapshot, receipt, redacted audit and search refresh together. The application returns a receipt
only after commit succeeds.

`editAuthorTranslation` and `restoreAuthorTranslation` both accept the target author,
locale and expected head. The expected version uses a canonical positive decimal string.
`addAuthorTranslation` takes a command UUID, author UUID, exact locale, name and optional
biography. The exact locale must have no head. The first accepted version is `"1"`.
Success returns `AuthorTranslationAccepted` with the author ID, locale and new head.
A stale head returns `AuthorTranslationStale` with the current UUID and version. An edit with
identical name and nullable biography at the expected head returns that head as
`AuthorTranslationAccepted`. The command keeps its receipt for replay after later edits.
Missing translation or source, authorization, invalid fields and changed replays have
typed outcomes. Malformed scalar inputs use redacted `BAD_REQUEST`. All three operations
use the same exact-origin rule, session budget and local write deadline as author creation.

Tag creation follows the same editorial authority and confirmed-commit policy as author
creation. Its fingerprint is SHA-256 over `cms.tag.create/v1` and a zero byte, followed by the
case-preserved identifier, exact locale and title. Each field is UTF-8 with an unsigned varint
byte-length prefix. The client command UUID scopes the receipt separately. A repeated command
returns the initial tag and revision IDs after checking the locked actor's current authority.

`createTag` accepts a command UUID, identifier, exact locale and title. It returns `TagCreated`
with the tag and initial shared/localized revision IDs. Unknown fields are rejected by the
schema. Invalid content returns a typed field, and an occupied identifier or authorization
failure returns a typed rejection. Malformed scalars use redacted `BAD_REQUEST`. The mutation
uses the same session, exact-origin and local write budgets as author creation.

Tag writes select either shared fields or one exact locale. The command records the tag UUID,
expected revision UUID and positive scope-local version. Adding a locale records a zero
expected UUID and version 0 and succeeds only when that locale has no head. Shared edits
carry the validated identifier. Localized edits carry a title in the target locale. Restore
identifies an immutable snapshot owned by the same tag and scope. Retirement selects only
the shared scope.

The tag-write fingerprint is SHA-256 over `cms.tag.write/v1` and a zero byte, the action byte
(1 edit, 2 restore, 3 retire, 4 add locale), raw tag and expected revision UUIDs, and Go signed
varint version. The next field is a length-prefixed locale, empty for shared scope. Edit
appends the exact identifier or localized title. Locale addition appends the title. Restore
appends the raw source revision UUID. Retirement has no extra payload. Text lengths are
unsigned varint UTF-8 byte counts. The client command UUID scopes the receipt separately.

The same editorial transaction flow checks fresh authority before replay for creation and
tag writes. It validates the receipt against its command before commit and exposes it only
after commit succeeds. A new tag write locks the owning tag before inspecting its scoped
head. An unchanged edit may return that head. Restore against a retired tag is permitted
only in shared scope, so restoring localized text cannot reactivate a tag.

`editTagIdentifier`, `restoreTagShared` and `retireTag` take a shared target.
`editTagTitle` and `restoreTagTranslation` take an exact-locale target. Both targets
require the tag UUIDv7, expected immutable revision UUIDv7 and canonical positive decimal
version. `addTagLocale` instead takes the tag UUIDv7, explicit locale and title. Every
mutation requires a separately scoped client command UUID. These six mutations are mounted
in the standalone API and use the existing session, exact-origin and write admission rules.

`TagWriteResult` is a closed union of an accepted scoped head, typed invalid field, typed
rejection, current-head conflict or command conflict. Accepted locale is null for shared
metadata and the exact enum locale otherwise. Versions use the same lossless decimal format
as author heads. Repeating a no-op retains its immutable head and receipt. Malformed literal
or variable scalars return redacted `BAD_REQUEST`; infrastructure details never enter
results. Public/admin tag detail queries are verified below; history/index and editor/browser integration remain pending.

Shared author writes use a separate actor/operation/command receipt scope. The command binds the
author UUID and the expected shared revision UUID and positive version. Edit carries the canonical
slug, required linked user UUID and optional avatar UUID. Restore selects one shared snapshot of
the same author and copies its shared fields and retirement state into a new revision. Retirement
retains the author ID and history. Edit and retirement require a live author. Restore can use a
retired current head. Any result that makes a live author retired must enforce the same reference
checks. None of these operations modifies localized snapshots.

The shared SHA-256 fingerprint starts with `cms.author.shared/v1` and a zero byte, followed
by the action byte (1 edit, 2 restore, 3 retire), the raw author and expected revision UUIDs,
and the Go signed varint version. Edit appends the raw user and avatar UUIDs and the canonical
slug as a UTF-8 byte string prefixed by its unsigned varint length. An absent avatar is the
zero UUID. Restore appends the raw source revision UUID. Retirement has no additional payload.
The command UUID scopes the receipt separately.

These commands require `EditContent`. The transaction rechecks the locked active actor before
reading the receipt. An exact retry returns the original result even if the author is now retired
or has a newer head. A new command compares the locked shared head and reports the current head
and retirement status on conflict. The application returns a result after commit succeeds.

`editAuthorShared`, `restoreAuthorShared` and `retireAuthor` take a command UUID and a target
with the author ID, expected shared revision UUID and canonical decimal version. All three use
the same exact-origin rule, session budget and local write deadline as localized author writes.
`AuthorSharedAccepted` returns the resulting shared head and retirement status. A stale target
returns `AuthorSharedStale` with the locked head and retirement status. Missing scope or source,
retirement, an occupied slug and unavailable references return typed rejection codes. Malformed
scalars use redacted `BAD_REQUEST`.

Expected failures are data, not generic GraphQL errors:

- validation failure with field paths and stable codes;
- authorization denial;
- not found;
- stale revision conflict including safe current revision metadata;
- job already active;
- provider outcome unknown.

Unexpected errors expose only a stable internal-error code and request ID. Stack traces, SQL,
provider bodies, and secrets remain server-side and redacted.

## Query budgets

Before resolver execution, the server enforces configurable hard limits with production defaults:

- request body: 256 KiB;
- depth: 12;
- aliases: 20;
- root fields: 20;
- calculated complexity: 600;
- variables JSON nesting: 20;
- batch GraphQL requests: disabled;
- resolver deadline: 10 seconds for reads, 15 seconds for local writes.

Long-running translation, image, search rebuild, and social work is always a job mutation that
returns quickly.

## Resolver behavior

Resolvers map inputs, call one application use case, and map results. They contain no SQL,
authorization matrix, slug policy, provider call, or transaction orchestration.

Per-request loaders batch only immutable or request-scoped reads. Loader caches are never global.
Batch sizes are bounded, preserve input order, and return per-key errors.

## Public operations

Public operations expose only published localized projections:

- post by locale and slug;
- paginated posts by kind, author, or tag;
- authors and tags needed by public pages;
- locale-aware search;
- public media metadata;
- sitemap/feed-oriented listing fields.

`publicAuthorBySlug(slug, locale)` uses the canonical author slug and one exact enabled
locale in a single query. It returns the author ID, slug, locale, name, nullable biography
and optional avatar ID. A missing translation, disabled locale, retired author or invalid
slug produces `null`. The avatar ID is a media reference for presentation.

No public response exposes draft pointers, user identities, job details, audit metadata, provider
diagnostics, or raw object-storage credentials.

## Administration operations

Administration covers:

- post creation defaults;
- post drafts, autosave, publish, unpublish, restore, and revision history;
- authors, tags, external links, and media;
- typed metadata history, comparison, and optimistic restore without a draft/publish action;
- upload creation/finalization;
- job creation, inspection, cancellation, and allowed retry;
- AI call summaries;
- audit-event inspection;
- local user/role management and private identity-provisioning jobs for owners;
- system readiness and migration status for owners.

`publicTagByIdentifier(identifier, locale)` returns only the stable ID, exact identifier,
requested locale and title. Selection preserves ASCII case and uses the database C collation.
A missing tag/translation, invalid identifier, disabled locale or retired tag returns null.
There is no locale fallback and no public revision or retirement metadata.

`adminTag(selector: { id, locale })` requires `ReadDrafts` for OWNER and EDITOR. One
SQL statement returns shared fields and the optional exact stored translation with separate
revision UUIDs and lossless positive decimal versions. Retired tags and disabled locales
remain inspectable. Missing translations return null without fallback. Missing/non-v7 tag
IDs return null after authorization; malformed scalar UUIDs return redacted BAD_REQUEST.
An inactive local mapping invalidates authentication, matching the existing Auth contract.
Tag history and immutable snapshot inspection follow the exact-scope contracts below.

`adminTags(locale, first: 20, after)` uses the same editorial permission. The page
contains stable IDs, shared identifiers, retirement state and nullable exact-locale titles.
It includes retired tags and stored titles in disabled locales. Ordering is ascending by
immutable tag UUID; an edit cannot move a row across the continuation boundary. The maximum
page size is 100, subject to operation complexity. SQL fetches at most first + 1 rows in one
statement. A continuation is strict unpadded base64url over `tags:1:<locale>:<UUIDv7>`.
The decoder rejects noncanonical encodings, other resource namespaces and other locales.
An empty page has no end cursor and no next page; an exact final page retains its last cursor.
The author index retains its existing `authors:1:<locale>:<UUIDv7>` wire format.

`adminTagHistory(scope, first: 20, after)` requires the same editorial permission. The
scope contains a tag UUIDv7 and optional exact locale; omitted locale selects shared history.
It retains history for retired tags and disabled locales. Summaries return the immutable
head, closed action and creation time, ordered by descending version and revision UUID.
The maximum page is 100 with one SQL lookahead row. Each SQL scope branch is bounded before
the final union, and the nullable locale selects exactly one branch.

The history continuation is strict unpadded base64url over five pipe-separated fields:
`tags:1|<tag UUID>|<locale or empty>|<positive version>|<revision UUID>`. It is bounded to
150 encoded bytes and rejects foreign subjects, tags, locales and noncanonical versions or
encodings. Author history retains its existing format field `1` and wire bytes. Shared
metadata read types and page mechanics preserve the concrete author and tag interfaces.

`adminTagRevision(selector: { scope, revisionId })` requires the same editorial permission
before reading a snapshot. It returns an immutable summary plus either shared identifier and
retirement state or one exact locale/title. A restore also returns its same-scope source
revision UUID and version. Source lookup is bound to the selected tag and, for translations,
the exact locale. It never follows the live head or falls back to another locale.

Missing, non-v7 and cross-tag/scope revision IDs return null after authorization. Malformed
UUID scalars return redacted BAD_REQUEST. Retired tags and stored disabled locales remain
inspectable. Existing immutable rows and SELECT grants suffice; no schema or role change
is needed. The editor can compare two historical snapshots or compare one with adminTag.

`adminAuthor(selector: { id, locale })` requires `ReadDrafts` for OWNER and EDITOR. It reads shared fields
and one exact stored locale in a single snapshot. Each scope returns the current revision UUID
and a canonical positive decimal version string so JavaScript preserves the PostgreSQL `bigint`.
The shared response includes the linked CMS user ID, optional avatar ID and retirement state.
Missing translations return `null` without fallback, and a disabled locale remains readable by
editors for inspection. Anonymous requests fail with `UNAUTHENTICATED`. A missing or non-v7 ID
returns `null` after authorization.

The same permission gates `adminAuthorHistory(scope, first, after)`. Omitting the scope locale
selects shared history. Supplying one locale selects only its immutable snapshots, including
retained data for a disabled locale. Summaries contain the revision head, action and creation
time. The default page size is 20 and the maximum is 100, subject to the operation complexity
budget. Ordering is descending by scope-local version and revision UUID. Each continuation
encodes the author, exact scope and last sort position. Malformed and cross-scope cursors are
rejected with `BAD_REQUEST` before the history query. An empty history has no cursor.

`adminAuthorRevision(selector: { scope, revisionId })` returns one immutable snapshot in the
same authorized scope. The result has either shared fields or one exact translation. A restore
includes the source revision UUID and version from the same scope. Missing and cross-scope
revision IDs yield `null` after authorization. The admin can compare this result with
`adminAuthor` or another historical snapshot.

`adminAuthors(locale, first, after)` applies the same read permission to a bounded index.
Each entry contains the stable ID, shared slug, retirement state and nullable name for the
requested locale. The index includes retired authors and retains stored names in disabled
locales for editorial inspection. Entries sort by ascending author ID. The versioned
cursor binds that ID to the requested locale. Cross-locale or malformed cursors return
`BAD_REQUEST`. Page size and operation complexity follow the history limits.

Schema-level grouping does not replace application authorization.

## Ory browser flow

The static `/admin/login` page initiates or resumes an Ory browser login flow through `/auth`.
It renders Ory flow nodes safely, submits to the Ory-provided action, and never handles passwords
through GraphQL.

Browser session cookies are same-site, secure in production, HTTP-only, and scoped according to
the same-origin reverse proxy. The admin application uses `credentials: include` for GraphQL.

For each authenticated GraphQL request, the API calls the Ory public session endpoint using the
incoming cookie/header. A short bounded in-process cache may coalesce identical session checks,
but revocation delay must be documented and remain below 30 seconds. Cache keys are hashes, never
raw cookies.

## CMS user mapping

After Ory confirms a session, the API loads `cms_users` by Ory identity UUID and requires an
active row. Missing mapping, disabled user, unknown role, or malformed traits fails closed.

The principal passed to application use cases contains only CMS user ID, role, and request audit
context. Domain code does not receive Ory payloads.

## Permission matrix

| Capability | OWNER | EDITOR | Public |
| --- | --- | --- | --- |
| Read published content/media | yes | yes | yes |
| Read drafts/revisions | yes | yes | no |
| Create/edit/publish/unpublish/delete content | yes | yes | no |
| Upload/delete unreferenced media | yes | yes | no |
| Queue/cancel owned content jobs | yes | yes | no |
| Retry safe failed jobs | yes | yes | no |
| Resolve `OUTCOME_UNKNOWN` | yes | no | no |
| Rebuild search | yes | yes | no |
| View redacted AI/audit records | yes | yes | no |
| Manage users/roles/system configuration | yes | no | no |
| Run migration or destructive maintenance | yes | no | no |

Content permissions intentionally preserve legacy behavior for all authenticated users. The new
role split protects identity and operational control without silently reducing editor capability.

## Identity provisioning

Public registration is disabled. An owner mutation writes a durable `PROVISION_IDENTITY` job and
returns without calling Ory. The API binary does not include the Ory Admin adapter. A worker on the
private service network creates the Ory identity using a stable external command ID, then creates
the CMS mapping transactionally with job/attempt success. Result storage compares the immutable
command UUID/email/role and a fresh current lease; it never overwrites a colliding mapping or
re-enables a disabled user. Potential mapping/attempt lock waits precede the final DB clock and
expired tentative inserts roll back. Retries first resolve that external ID, so they cannot create a
second identity. A partial outcome remains visible and repairable; it is never reported as success.

Disabling a CMS user takes effect locally in the owner mutation and fails closed immediately. A
separate `DEACTIVATE_IDENTITY` job mirrors the state to Ory Admin. Reactivation requires the local
mapping and Ory state to succeed before an authenticated session is accepted.

Migration may import verified credentials through the Ory Admin API. Runtime GraphQL never
accepts or returns password hashes.

The pinned private directory uses external_id uniqueness and verified external lookup for stable
command IDs. It sends email-only traits, never roles/credentials. Deactivation verifies target
schema/state before PATCH. Pinned Ory excludes JSON Patch test, so this is not a schema CAS:
only CMS worker/importer own Admin access in the dedicated CMS namespace and never change mapped
identity schemas concurrently. The provider limitation and native regression are documented in
the Ory runbook.

## Security requirements

- CSRF protection follows Ory browser-flow requirements and same-site cookie rules.
- Mutations reject cross-origin requests outside the configured exact origin allowlist.
- Login, session lookup, job creation, and expensive queries have separate rate limits.
- Security-sensitive actions write audit events.
- Email, session IDs, cookies, authorization headers, provider keys, presigned URLs, and raw
  GraphQL variables are redacted from logs.
- GraphQL field suggestions may be disabled in production if they disclose owner-only names.

## Explicit browser auth gateway

What: /auth is a narrow browser gateway to the configured private-network Ory public origin.
Why: native Ory public routes deliberately redirect some Admin paths; unrestricted forwarding
would cross the private boundary. The API never receives an Ory Admin origin or follows redirects.

| Gateway path after /auth | Methods | Purpose |
| --- | --- | --- |
| /self-service/{login,settings,recovery,verification,logout}/browser | GET | Browser flow initialization |
| /self-service/{login,settings,recovery,verification}/flows | GET | Browser flow retrieval |
| /self-service/login | POST | Browser credential submission |
| /self-service/{settings,recovery,verification} | GET, POST | Settings and code/link callbacks |
| /self-service/logout | GET | Consume browser logout nonce |
| /sessions/whoami | GET | Current session |
| /self-service/errors | GET | Public flow error |
| /schemas/cms | GET | The single configured identity schema |

Braces above enumerate exact paths, not wildcard matching. Native /api initialization, registration,
Admin/legacy identities, session management/listing and all other methods/paths are denied before
upstream I/O. Native bearer validation remains supported; native login is not the static admin
browser protocol. Encoded/noncanonical path spellings are denied rather than normalized into an
allowed route. Unknown route/method denial uses 404 without exposing upstream route inventory.

Gateway implementation bounds: admission of at most 20 active requests before body allocation,
16 KiB incoming body, 64 KiB response body/headers and five-second request lifetime. Enforce actual
read/write deadlines as well as context cancellation; context alone does not stop a blocked body
read. No wait queue, proxy environment or retry is allowed. Stateful flow-init/logout GETs require
HTTP/1 with keepalive disabled so automatic reused-connection retries cannot duplicate effects.
Read the full bounded upstream response before forwarding headers; partial/oversized failures
return a redacted gateway error without cookies or body fragments. The transport bounds are verified locally; per-IP/native/runtime acceptance remains separately pending.

POST requires the canonical configured Origin; any supplied Origin must match exactly. Originless
email callback GETs remain supported under Ory code/CSRF controls. Drop client forwarded headers
and fix upstream Host/public URL context from configuration. Allow only exact session, continuity
and derived CSRF cookie names in both directions. The pinned provider derives csrf_token_ plus
SHA-256 of its normalized public base URL ending /auth/; the native signed-cookie test verifies
that trailing slash. Preserve expiry/deletion cookies and required Secure/HttpOnly/SameSite/path
semantics. Reject private/foreign/noncanonical Location values; allow only the canonical public
origin with exactly /admin or /admin/... or an allowed /auth path. JSON action/redirect/logout
URLs require independent admin validation; Location filtering alone is insufficient.

Abuse controls are process-local and bounded to 256 RemoteAddr IP entries, with no trust in XFF.
Saturation denies new keys rather than evicting live limits. Idle expiry is two minutes, longer
than a full bucket refill. Session/read buckets allow 200 requests/s with burst 20; flow-init
10/minute burst 10, login submit 30/minute burst 5, account/recovery/verification 10/minute burst 3,
logout 30/minute burst 5. These operational defaults preserve the 100 requests/s acceptance target
without sharing credential-submit limits. Behind ingress, its IP deliberately shares a bucket
until an explicit trusted-proxy policy is designed. Do not silently trust client forwarded IPs.
Gateway admission/rate rejection is 429; invalid origin is 403; oversized body is 413; malformed
request is 400; upstream/redirect/protocol failure is a redacted 502. Provider public 4xx flow JSON
remains visible for the static UI. Responses are no-store and nosniff; payloads/headers are not logs.

## Current principal query

viewer is nullable and exposes only the CMS-owned UUID and closed OWNER/EDITOR role. It accepts
no identity selector. Anonymous, revoked, unmapped or locally inactive sessions yield null. A
provider/storage outage or cancellation remains a safe error rather than anonymous success.
Mixed public/current-principal reads retain public data. Authorization belongs to the application
use case through an explicit request-scoped authorization port; resolvers only map the result.
ReadSelf uses capability 13 for both known roles, is never public and leaves prior IDs unchanged.

The request transport applies shared session-lookup quota lazily once before private auth work,
then delegates every capability check to the application scope. The canonical operation deadline
exists before scope creation. UUID uses the existing pinned gqlgen builtin binding rather than
introducing a handwritten any-based scalar callback. Public-only handler test construction may
leave auth unconfigured; private access then fails unavailable. Runtime composition configures
auth and its session quota together and never starts a protected success path without them.

The application AuthScope validates capabilities before invoking its narrow Authenticator port.
Request quota decorates Authenticator rather than Require, so public or unknown capabilities
never spend a session token. Existing application authentication coalescing also coalesces quota;
the transport introduces neither a second cache nor a second role/capability matrix.

Unconstructed credentials return ordinary anonymous state inside the application scope before
invoking Authenticator, so absent/ambiguous inputs spend no session-lookup quota. Infrastructure
failures use AUTH_UNAVAILABLE, lookup rejection uses RATE_LIMITED, and canonical deadline/cancel
codes take precedence over those classifications. Nullable viewer absence is successful data;
an error-bearing null viewer must not trigger the admin logout path.

Runtime requires CMS_PUBLIC_ORIGIN and CMS_ORY_PUBLIC_ORIGIN explicitly in every mode. The first
is a canonical browser-visible allowed-origin member; the second is the provider public service
address, normally private-network HTTP. CMS_ORY_TIMEOUT defaults to two seconds and cannot
exceed five. Unknown Admin-origin keys are rejected. Exact supported host/port forms are listed
in the configuration runbook; parsing performs no provider health request.


### Provision acceptance identity and request comparison

What: compare versioned normalized provision bodies (canonical mailbox plus closed CMS role)
under the accepted actor/operation/client-command idempotency key. Why: case/outer whitespace
variants are the same request; a changed mailbox/role must conflict rather than reuse old results.
The SHA256 domain frame is cms.identity.provision/v1 plus zero separator, one validated role byte,
then canonical mailbox bytes. It is a comparison fingerprint, not secret encryption or a log value.

Client command UUIDs are scoped, not globally unique across actors/operations. The accepted job's
persisted globally unique UUID supplies the worker's stable external provision command ID; retries
retain it. This avoids aliasing identities when different owners reuse a client UUID. The public
command key and private provider identity are separate ownership concerns. Private worker input
validation/result fences remain unchanged.

Application command authorization precedes transaction writes/private provider effects; public
session checks and local authority reads remain authentication work. Durable acceptance must re-read/
lock the actor inside its local transaction and enforce active OWNER authority there as well;
a request-scoped principal snapshot cannot authorize writes after a concurrent local revocation.
Idempotency/job/audit writes commit together. Local SQL and restricted-grant acceptance are verified; real transport
commit-ack recovery is verified locally. The API verifies the restricted login before opening
its listener and exposes the typed provisionIdentity mutation.


The application Provisioning use case requires a bounded operation and ManageUsers before its
local transaction callback. LockActor must re-read and hold that exact local actor through commit;
the application independently checks matching ID, active state and current OWNER capability.
AcceptProvision may compare the scoped key and insert job/receipt/audit only after that check.
A valid job UUIDv7 is checked inside the callback so a malformed receipt forces rollback.
A receipt is exposed only after the store confirms successful commit. Commit error/connection
loss can be indeterminate, not proof of rollback; same-key replay must recover a committed receipt.
Expected forbidden/unauthenticated/validation/conflict errors remain stable data classifications;
private cause chains stay available internally through errors.Is/As without diagnostic exposure.
This policy and the local pgx/sqlc transaction/lock/replay/conflict/rollback are verified with real
PostgreSQL. Restricted API grants and standalone authority-probe acceptance are verified. Real transport
commit-acknowledgment-loss recovery is verified in P03.04b2d. P03.04c verifies restricted API
startup, native Ory OWNER login, a typed GraphQL receipt and private worker completion. The
selected mutation checks exact Origin before session lookup. Browser commands require an
allowlisted Origin. A valid unambiguous bearer credential may omit it. A supplied Origin
must match exactly for either credential form. The job quota charges each authorized command
at most once before its transaction. It is per socket peer with a burst of three and a refill
of one token every six seconds. The session quota is independent.


### Last active owner

The owner approved this rule on 2026-11-03. Disabling or demoting the last active CMS OWNER
requires another persisted active OWNER mapping. Pending provision jobs do not count.

The application checks the caller's current OWNER role inside a local transaction. The store
must acquire the common transaction guard before locking the actor and target rows and hold it
through commit. This serializes competing reductions before either counts the remaining owners.
If the actor is still authorized, an exact retry returns its stored receipt before checking the
target's current state. A new command against an inactive target or requesting its existing role
is rejected without an audit or receipt. The application returns a receipt only after a confirmed
commit.

Disablement changes the local active flag and queues private Ory deactivation in the same
transaction. A role change only changes the local role. PostgreSQL accepts the matching audit
and receipt with each effect. Real PostgreSQL tests verify the restricted writer, common guard and last-owner race.
GraphQL exposes `disableUser` and `changeUserRole` as typed mutations. Both take a client
command UUID and a local user UUIDv7. Role changes also take the closed desired role. A
successful disable returns the local user and deactivation job IDs. A role change returns the
local user ID. Typed denials distinguish last active owner, missing or inactive target, unchanged
role and authorization failures. Both mutations use exact Origin and write deadlines.
Only disablement creates a job and consumes the shared job quota after authorization.

A native process test verifies the local access denial while the Ory token still works.
A separate restricted worker completes the queued job and Ory subsequently refuses the token.
The same test verifies that the next request sees the new role and that disable replay returns
the original job ID.
