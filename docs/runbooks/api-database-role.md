# API command-acceptance database role

**What:** [api.sql](../../db/roles/api.sql) prepares exact permanent-object grants for a fresh API
login; [api_role.sql](../../db/queries/api_role.sql) and APIReadiness verify effective authority
read-only. **Why:** local acceptance needs actor locking, targeted mapping updates and complete
job/receipt/audit writes while keeping worker transitions and retained history isolated.

## Capability boundary

| Object | Granted capability |
| --- | --- |
| locales | SELECT code/enabled/default/display/order/search configuration |
| cms_users | SELECT id/external id/email/role/active; UPDATE active/role/updated_at only |
| jobs | SELECT complete envelope; INSERT id/kind/semantic key/payload/creator |
| idempotency_keys | SELECT; INSERT actor/operation/command/hash; UPDATE state, typed results, unchanged author/tag receipt flags, tag results and completion |
| audit_events | SELECT; INSERT typed event columns including author and tag targets, excluding creation-time override |
| authors | SELECT identity, profile, revision state and timestamps needed by queries; INSERT initial head; UPDATE shared profile fields, revision pointers and timestamps |
| author_translations | SELECT and INSERT profile text and revision head; UPDATE name/bio/origin/version/current revision |
| author revisions and metadata changes | SELECT columns needed by acceptance checks, including metadata command scope; INSERT immutable snapshots and change |
| tags and tag revisions | SELECT fields needed by acceptance, search and history; INSERT heads and immutable snapshots including retirement; UPDATE shared identifier/head/timestamps |
| tag_translations and revisions | SELECT exact-locale title and revision fields; INSERT localized heads and snapshots; UPDATE title/origin/version/current revision |
| search_documents | SELECT projection inputs; INSERT and UPDATE derived post/author/tag fields; table-level DELETE for projection removal |
| job_attempts | SELECT job_id/attempt_number/finished_at/outcome only |
| Atlas history | SELECT version/applied/total/error |
| Schemas | USAGE public and atlas_schema_revisions |

The API can lock user rows because it has column-level UPDATE. The test revokes all three
mapping UPDATE grants and observes SQLSTATE 42501 on actor locking. See
[SELECT](https://www.postgresql.org/docs/18/sql-select.html). The API adapter acquires the
transaction-scoped advisory lock (763002, 3) before actor and target row locks at READ COMMITTED.
It checks active owners and writes the local effect and acceptance records with this lock held.
Author creation locks the actor row, reads the scoped receipt, and on a new command inserts
the heads, snapshots, projection and audit before completing the receipt. Public author lookup
adds read access to the author deletion marker so the SQL selector can exclude retired authors.
Translation edits lock the author root with `FOR NO KEY UPDATE`. PostgreSQL requires UPDATE
on at least one column for that lock. The grant covers `authors.id`, whose changes are blocked
by the retained revision foreign key. The adapter locks the actor first and reads the exact
translation head after acquiring the author lock. The role can refresh and remove derived
search documents. It cannot delete canonical author or revision rows or access media tables.

The API login is a trusted service credential. Standalone SQL issued as that login can change
local authority without recording a command and can bypass the last-owner rule. The application
adapter applies the rule before accepting an authority change.

Deferred invoker-security checks read full linked job/key/audit records. Queue-head validation
counts attempts; retained-attempt validation also reads finished_at/outcome. Real commit first
failed42501 without these reads. Only those four attempt columns are granted: lease owner/expiry,
dispatch, provider request ID, retries and attempt writes remain inaccessible. Existing applied
migrations and invoker-security functions stay unchanged.

No private apply-result/failure/retry function EXECUTE is granted. There is no job state/payload
UPDATE, mapping INSERT/DELETE or identity/email UPDATE, ledger identity/hash UPDATE, audit mutation,
retained-history deletion/truncation, persistent DDL, ownership, membership or grant option.

Database PUBLIC CONNECT/TEMPORARY defaults are separate operator policy, as in the worker role
contract. This object-grant template does not revoke global/database PUBLIC privileges or promise
to deny temporary tables. An actual temporary table transaction remains compatible with the
probe; permanent DDL and permission expansion are tested independently. Authored queries are
qualified and never execute client SQL. The private Ory database/network access policy remains
separately owned; this template grants nothing in another database.

## Read-only authority probe

NewAPIReadiness checks the expected Atlas revision/history, original login/backend identity,
strict login flags, no memberships/ownership, and the exact effective permanent relation/column
matrix, including PUBLIC privileges and grant options. It also checks required column existence,
unexpected sequence privileges, executable user SECURITY DEFINER functions and denied worker
function signatures. A table/column disappearing cannot silently shrink the expected matrix.
It performs no role creation, grants, migrations or provider calls.

External link history adds column-level SELECT on `created_at` in
`external_link_revisions` and `external_link_translation_revisions`. Apply these two
read grants to the approved existing API role before starting an updated API. The
startup probe rejects a role missing either grant.

External link restore requires column-level UPDATE on `external_links` (`target_url`,
`row_version`, `current_revision_id`, `updated_at`, `deleted_at`) and on
`external_link_translations` (`title`, `origin`, `row_version`, `current_revision_id`).
It also adds `deleted_at` to the existing INSERT grant on `external_link_revisions`.
External link edits add SELECT on `external_link_translations.origin` for the deferred
receipt check. The locale registry uses an advisory lock and needs no API write grant.
Apply these exact deltas to the approved existing role before starting the updated API.
Identity, locale keys and existing snapshots remain protected from updates.

The post search writer reads `created_at` from both post revision tables.
It inserts POST source IDs and SEO text into `search_documents` and updates
the existing document's source revision IDs and SEO text. Apply those column
grants from the template after Atlas `20261113001400`. The API readiness
probe requires the same effective privileges.

Protected publication also reads `posts.created_at` and
`post_slugs.is_draft`. It writes only `posts.published_global_revision_id`,
`posts.first_published_at`, `post_translations.published_revision_id`,
`post_slugs.is_published` and `post_slugs.redirect_slug` beyond the existing
draft grants. Apply the explicit publication receipt SELECT and INSERT grants
from the template. Receipt UPDATE and DELETE remain unavailable. Apply these
grants to the approved API role after the matching Atlas migrations.

Post history adds column-level SELECT on `post_changes.source_change_id`,
`post_global_revisions.post_id` and
`post_translation_revisions.source_revision_id`. The readiness matrix
includes these grants. History queries do not mutate snapshots or select
Ory account data.




internal/api.Run calls this probe before listening. Runtime HTTP readiness checks the Atlas
revision. The process test verifies refusal with the migration owner login and successful
startup with a restricted login. The native test runs the API and worker under separate
restricted logins and verifies committed provisioning through Ory. Real commit acknowledgment
loss is verified locally. See [transport-loss tests](provision-acceptance.md#commit-transport-loss).

## Prepared operator application

First apply accepted Atlas migrations. Provision a fresh LOGIN with NOSUPERUSER, NOCREATEDB,
NOCREATEROLE, NOINHERIT, NOREPLICATION, NOBYPASSRLS and no memberships. Credentials and database
CONNECT/TEMPORARY policy belong to separately authorized operator provisioning. Never reuse a
migrator/worker login or reconcile an unknown role by blindly applying additional grants.

After separately authorized production provisioning, a configured service can apply:

~~~sh
PGSERVICE=cms_admin psql --single-transaction --set=ON_ERROR_STOP=1 \
  --set=api_role=cms_api --file=db/roles/api.sql
~~~

The file has an identifier-quoted placeholder and no password. This is a prepared procedure,
not a production action performed by these changes. Runtime startup only validates grants. For an approved upgrade, quiesce API and worker
traffic before applying the new Atlas revision and updating the API login grants. The current
author grant update also revokes the former column-level UPDATE on the author ID. Start the
matching API and worker, verify readiness, then resume traffic. Exact readiness prevents
overlap across schema versions and prevents either API build from accepting the other grant
matrix. For rollback, use a compatible build against the new schema or restore the previous
database and grants from the approved backup with writes paused. Restarting an older binary
alone cannot restore service after the schema change.

## Actual local evidence

Run task test:integration -- -race -run '^TestAPIRole'.

An actual fresh restricted login commits and replays one complete bundle through the application/
pgx/sqlc path, reads locales and satisfies the probe.31 real SQL probes require42501 for private
worker effects, mapping identity/history/envelope changes and persistent DDL. Private STRICT functions
use non-null synthetic arguments: NULL calls can be folded without executing the function, so
they cannot prove an EXECUTE denial. No source credential or provider effect is used.

Twenty committed privilege/schema variations must fail readiness: missing grants/columns,
extra user/job rights, grant options, database/schema ownership/create, membership/login flags,
private/SECURITY DEFINER/owned functions, sequences and unrelated table reads. Root SET ROLE and
SET SESSION AUTHORIZATION cannot masquerade as the original API login. A missing updated_at
column initially returned ready; the new explicit expected-column check fixes that real RED.

Fixtures validate the explicit local base database, create their login before their owned
Atlas-migrated database, and apply the exact template inside a transaction. Cleanup closes owned
connections, drops that database (and its object grants), then drops only its ephemeral login.
It does not disable immutable history or use DROP OWNED in a shared database.

### Scoped tag writer

Tag commands lock the actor before receipt lookup, then the owning tag with
`FOR NO KEY UPDATE` before reading a shared or exact-locale head. A changed save writes
its scoped snapshot, refreshes affected search rows, inserts one redacted audit and completes
the receipt in the same transaction. No-op edits only complete the unchanged receipt.
Deferred commit failure returns no success and rolls back every effect.

The role requires UPDATE on tag identifier/head/timestamps, localized title/origin/head
and the tag unchanged-receipt flag; snapshot INSERT includes the retirement marker.
Existing installations must reapply the role script after the corresponding schema migration
before starting this API version. The exact read-only startup probe rejects missing or
extra privileges. Production role/schema changes retain their separate approval boundary.

### Tag history timestamp access

The tag history API additionally requires SELECT on `tag_revisions.created_at`. The
localized revision timestamp was already readable. No schema migration is required because
both columns already exist. Reapply the committed role script before starting this binary;
the exact startup probe rejects the previous grant set. Production changes need approval.

A rollback to the prior binary must restore its matching committed role grants before
startup; the prior exact probe rejects this additional column. No retained data is changed
by this grant revision. Local native tests use fresh owned roles; production upgrade and
rollback execution remain unverified.

### External link creation grant update

The link creation adapter requires column-level INSERT and SELECT on link heads and
snapshots, receipt completion columns, and the audit target column. Its URL uniqueness
trigger uses SELECT and UPDATE on the fixed registry's bucket_id. The registry trigger
permits no-op updates and rejects key changes. The regenerated readiness probe requires these grants. Apply the matching role template
before deploying this build. Restore the previous grant matrix before rolling back.

Verify the grant template and regenerated readiness query together in a disposable
database. The link creation integration tests cover replay, actor locking, deferred
commit failure, and denied mutations of history and the registry.

### Post editor draft read grants

The editor read adds column-level SELECT on the shared and localized published
pointers and localized revision title, Markdown, slug and SEO fields. Publication
updates remain outside this role. Apply the matching API role template before
starting the new binary. Restore the matching previous grants on rollback.
This changes privileges on existing columns and requires no schema migration.

### Editorial post list grants

The post list adds column-level SELECT on `post_translation_revisions.post_kind`,
`post_global_revision_authors.author_id` and `post_global_revision_tags.tag_id`.
Apply the matching API role template and use the same revision of the exact
readiness check. Restore the previous grant matrix on binary rollback.

The shared editor projection additionally requires column-level SELECT on the
shared revision's `attachment_id` and both relation tables' `position`.
The read uses the same statement as the localized draft. The matching role
template and readiness manifest must be deployed together.

The published route query additionally needs column-level SELECT on
`post_slugs` (locale, normalized slug, post ID, published flag, redirect slug)
and `posts.first_published_at`. Apply the matching role template and readiness
manifest together. The runtime role receives no route writes here.

### Post restore grants

Post restore needs column-level reads of historical reference positions and
relation counts, inserts of source provenance on new revisions and changes,
and scoped SELECT and INSERT on `post_restore_receipts`. The receipt trigger
writes audit in the same transaction. Apply Atlas migration
`20261113001500` before applying the matching role template and starting the
binary with the regenerated readiness probe. Use the previous grant matrix
when rolling back the binary. Preserve accepted revisions and receipts.

### Retained route grants

Apply Atlas `20261113002000` before the API role template for this build.
Publication and exact-locale withdrawal read and update `post_slugs.is_retained`
using a column grant. The API still has no DELETE on the slug registry.
Restore the previous exact grant matrix for a binary rollback. The prior
binary cannot manage retained route transitions after withdrawal is enabled,
so keep the updated route writer active until such rows are reconciled.

### Exact-locale withdrawal receipts

Apply Atlas `20261113002100` before installing this API role template.
The role gets only scoped receipt reads and inserts. The deferred
acceptance check requires the matching withdrawal marker, protected
route and search transition before commit. The receipt trigger writes
audit operation 17. Preserve the receipts when rolling back the API
binary. Retention keeps their referenced revisions for exact replay.

### Whole-post withdrawal receipts

Apply Atlas `20261113002200` before applying the matching API role template.
The role writes one receipt and its locale rows and reads them for replay.
The publication writer can read and clear `post_translations.wide_withdrawal_id`
when it republishes a locale. Deferred checks bind the whole batch to the
receipt, the retained slugs, and the absence of public heads and search
projections. Audit uses operation 18 and action 30.

Keep both receipt tables and their revision references during rollback.
Binaries predating this schema cannot clear the new marker on republication.
Keep the matching writer active, or reconcile and rehearse a binary and schema
rollback before resuming writes.

### Live post reference key

Atlas `20261113002300` adds the computed live post key and replaces the
internal link FK with a restrictive FK against that key. The API grants
stay the same. Existing link inserts use the checked true default.

Rehearse the rewrite of `posts` and validation of the existing link
table before production. Inspect for retained links already pointing
to soft-deleted posts before applying the migration to imported data.
Resolve any such rows through the import review. The migration rejects
inconsistent links rather than losing history.

### Post deletion receipts

Apply Atlas `20261113002400` and install the matching API role grants.
The role selects and inserts receipt columns. Its insert activates one
trigger scoped to the receipt's post. The trigger is owned by the schema
owner and executable by neither the API login nor PUBLIC. The login
keeps its existing prohibition on direct slug deletion or updates to
`posts.deleted_at`. Deferred validation and the audit check fail closed
if a receipt can leave any public state or an audit lacks its receipt.

### Media upload intent grants

Atlas `20261113002700` adds the media upload declaration. Reapply the
API role manifest after the migration and before starting the matching
binary. It includes column-level INSERT for declarations and SELECT
for receipt fields. The API readiness probe requires those exact
grants. The API has no UPDATE or DELETE grant on upload intents at this
stage.

Atlas `20261113002800` adds column-level INSERT for a finalization
observation and SELECT for its receipt. Reapply the role manifest
before starting the matching binary. The API uses the receipt insert to
transition the upload and enqueue job 11 atomically. It cannot execute
the trigger functions or update the upload directly.

The finalization service reads the declaration length, MIME, optional
SHA-256 and verification job ID before deciding whether to call S3.
The exact SELECT manifest includes those columns. Reapply the updated
manifest for existing API roles before starting this build.

## Public media metadata

Refresh the API column grants from the reviewed template before starting an
API build that exposes publicMedia. Startup validates the exact grants.
The query needs the live media ID and blob relationship, approved image
metadata, and current locale text. The public projection never returns
object keys, creators or history.
Protected editorial lookups additionally need the current revision token
and the named historical text snapshot columns. ManageMedia authority is
checked before those queries. The API role still has no blob-key or creator
access for media and no media-text write grants at this checkpoint.

## Private file grant identity

The mediaDownload build additionally requires SELECT(sha256_digest) on
media_blobs. It reconstructs the core content-addressed key from this exact
32-byte digest and the existing bounded byte length. SELECT(object_key),
creator access and blob writes remain forbidden. Startup now rejects a
missing digest privilege or an extra object_key privilege.

Reapply the reviewed API role manifest before starting this build. There
is no new schema/data migration. Grant and binary versions must match:
rollback to the preceding build also reapplies its preceding manifest,
removing the added digest grant, because exact readiness rejects extras.
Perform this as a controlled maintenance/cutover step; no production role
has been modified. PostgreSQL acceptance proves the restricted role can
read a live blob without translated text and cannot read retired media.
