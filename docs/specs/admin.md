# Static administration application

This document defines the browser application boundary and editor behavior. The application is a
client of GraphQL and Ory, not a second backend.

## Stack

- Next.js with `output: "export"`.
- React and strict TypeScript only.
- pnpm with an exact package-manager version.
- Biome for formatting and linting.
- shadcn/ui source components and Radix primitives where shadcn uses them.
- Lexical and official Lexical packages for rich editing.
- TanStack Query for server-state caching.
- GraphQL Code Generator for operation result/input types.
- Native `fetch`; Apollo Client is excluded.

Dependencies require an explicit use case, size review, active maintenance check, and exact lockfile
resolution. Runtime packages are not added for trivial utilities available in the platform.

## Static routing

All application entry points are known at build time. Entity IDs and filters use query parameters:

```text
/admin/
/admin/login/
/admin/account/
/admin/recovery/
/admin/verification/
/admin/auth-error/
/admin/posts/
/admin/posts/edit/?id=<uuid>&locale=<locale>
/admin/authors/
/admin/authors/edit/?id=<uuid>
/admin/tags/
/admin/media/
/admin/jobs/
/admin/ai-calls/
/admin/users/
/admin/audit/
```

No runtime dynamic route, Next.js middleware, API route, route handler, Server Action, image
optimizer, draft-mode API, or server-only authentication helper is allowed.

## Visual system

The existing CMS supplies visual evidence only. Reuse its neutral OKLCH palette, compact density,
sidebar proportions, typography hierarchy, focus treatment, and form rhythm. Do not copy Payload
runtime components or generated CSS wholesale.

Design tokens live in one CSS layer and support light/dark themes. Components consume semantic
tokens, not raw color values. The UI keeps RevoTale's lightweight, privacy-respecting positioning
and avoids marketing copy that narrows the company to web applications.

## Application boundaries

Feature folders own operations, validation adapters, views, and tests. Shared UI contains only
generic primitives. GraphQL documents are colocated with their feature but generated output is
isolated and never manually edited.

Browser code never reconstructs authorization rules. It hides unavailable actions for usability,
while the API remains authoritative.

## Login and session

The login page renders Ory browser-flow nodes using an explicit allowlist of node types and
attributes. Unknown nodes fail visibly rather than injecting arbitrary HTML. Password and recovery
forms submit directly to the Ory flow action. Password settings after recovery, verification
and public flow errors have dedicated static routes. Validate every provider ui.action, logout
and redirect URL against the canonical same-origin /auth or /admin boundary before submitting
credentials or navigating; provider JSON is untrusted data, not authority.

Application startup queries the nullable viewer principal operation. A successful null viewer, an
UNAUTHENTICATED result or HTTP 401 clears server-state caches and starts a fresh login flow.
Provider/storage unavailability remains visible and does not masquerade as logout. It never stores
session tokens in localStorage.

## Post list and editor

The post list supports search, locale, publication state, post kind, author, and tag filters with
URL-backed state. Pagination uses server cursors ordered by updated timestamp and post ID,
both descending. Search matches case-insensitive substrings in the current locale's draft title
and Markdown. Kind comes from that draft and author/tag membership from the current shared draft.
A row counts as published when both its locale and shared published pointers exist. Bulk actions are excluded until their atomic and
authorization semantics are specified.

The editor loads one locale translation plus its current global and translation draft/published
pointers. It tracks:

- last confirmed global and translation revision IDs;
- local dirty state;
- autosave state and error;
- current locale and missing translations;
- revision origin/provenance;
- pending jobs affecting the translation.

Autosave waits three seconds after the last edit and sends every expected revision ID for pointers
the change may move. Only one autosave is in flight per editor. A newer local edit queues one next
save rather than parallel writes.

On conflict, autosave stops. The UI displays current server content, local content, and revision
metadata. The editor may copy local Markdown, reload current, or deliberately create a new revision
after explicit comparison. It never silently overwrites.

Revision history switches between shared details and the editor’s exact locale.
It loads retained entries by cursor and compares the selected snapshot with the
last confirmed draft of that scope. Restore sends the compared draft ID and the
historical source ID. It pauses editing until the committed head is verified,
keeps the same command on ambiguous responses, and requires a new comparison
after a stale rejection. The published pointers stay unchanged.

The publication panel shows the selected locale’s current public state.
Withdrawal asks for confirmation of that locale and binds the command to
the published shared and locale revisions visible when confirmation opens.
During an ambiguous result the editor retains the original command and
pauses publication until retry resolves. After acceptance it re-reads the
current published pointers without replacing local draft fields. A later
publication can therefore remain visible after replay of an earlier withdrawal.

Whole-post withdrawal reads the complete published set before opening
confirmation. It lists each affected locale and marks disabled locales
that still have a published head. Confirm sends that exact set and shared
revision. Publication and exact-locale withdrawal pause while the
whole-post command is pending. A stale result requires a fresh review;
an ambiguous result keeps the exact command available for retry. Successful
withdrawal refreshes the selected locale's public pointers and preserves
the editor's local draft fields.

Post deletion asks for explicit confirmation after loading the current
editorial state token. It pauses draft editing, publication, withdrawal
and restore until the command resolves. A stale state requires a fresh
confirmation. A retained-reference conflict explains why deletion was
refused. On an ambiguous response the editor keeps the original command
UUID and token in memory. An accepted receipt closes the draft, refreshes
the post list and moves focus to the deletion confirmation.

## Lexical and Markdown

Markdown is canonical. The supported reversible subset includes:

- paragraphs and hard/soft line breaks;
- headings;
- bold, italic, strikethrough, and inline code;
- ordered and unordered lists;
- block quotes;
- fenced code blocks with optional language;
- links using normal HTTP(S), `micro_post://`, and `external_link://` targets.

Tables, embedded HTML, arbitrary decorators, and custom nodes are excluded until a complete
Markdown round-trip and sanitization contract is approved.

The adapter has property tests and fixtures proving:

```text
Markdown -> Lexical -> Markdown -> Lexical
```

preserves the supported semantic tree. A raw Markdown view is always available. Unsupported input
is preserved as plain Markdown or rejected with a precise location; it is never silently dropped.

Internal-link UI searches posts but stores stable `micro_post://<uuid>` targets. External-link UI
creates/selects an external-link record and stores `external_link://<uuid>`.

## Other administration areas

- Authors: localized name/bio, stable slug, linked user, avatar, and referenced-post visibility.
- Tags: global identifier, localized display title, and referenced-post visibility.
- Media: direct upload progress, verified metadata, localized alt/description/caption, references.
- Jobs: state, attempt history, lease-safe cancellation, failure class, and allowed retry action.
- AI calls: redacted provider/model/policy/usage metadata; full content only with owner permission
  and within retention.
- Users: owner-only provisioning, disablement, and role change.
- Audit: owner/editor-filtered event list without secret or content-body exposure.

Static administration adds the configured temporary-upload S3 origin only to
connect-src, alongside self. Invalid or wildcard origins are rejected at
startup. Script hashes, form-action and frame restrictions are unchanged.

The media upload form captures enabled locale, required alt and optional
description/caption. Empty optional inputs declare null. Its current picker
accepts PNG, JPEG, WebP and GIF up to 20 MiB, matching the implemented worker
decoders. This is narrower than legacy image/*; additional format parity
remains an explicit media acceptance gap. Retry keeps the same command and
completed transfer stages after an unknown response. Finalized progress uses
an opaque upload ID in the URL, so reload resumes status observation; files,
signed grants and commands stay in memory. Reload does not resume a transfer
that was not yet finalized. Phase progress is shown without invented byte
percentages. Terminal failure and expiry offer New upload; status failures
have a separate retry. Successful verification refreshes the media list.

The media library uses /admin/media/ with a default-registry locale selector,
20-item keyset pages, filenames and verified MIME, dimensions and byte counts.
Missing exact-locale alt text is labelled No translation. Changing locale
returns to the first page. Protected media queries use the session-scoped
in-memory cache and are cleared on logout or principal change. Until binary
delivery is requested, the table remains metadata-only; selected records provide on-demand previews.

Media row buttons open exact-locale text editing. A missing translation
uses Add media translation; existing text uses its captured revision ID
and row version. Include description and Include caption distinguish
null from an explicit empty value. Incoming query refreshes do not replace
the current editing snapshot. A stale save retains the draft, blocks another
save and offers an explicit Reload current media text action. Unknown
responses lock the fields and retry the exact command. Closing the panel
returns keyboard focus to the selected row. The table groups MIME, dimensions
and byte count into File details so filenames remain readable on narrow
screens. Media forms reuse the existing light/dark tokens.

Media history reads 20 revisions per cursor page and compares immutable
selected text with a freshly read current head. The comparison preserves
Not set versus Empty text and displays the current version. The selected
revision shows its action, creation time and restore provenance. History
review locks editing, row selection, pagination and locale changes until
closed. It preserves the unsaved editing snapshot; confirmed restore
replaces it only after a fresh committed read. Close history returns focus
to the metadata heading. Opening history focuses its heading.

Restore confirmation captures the selected source and current expected
revision/version. Unknown results keep that command and lock selection
until retry. A stale restore requires an explicit successful reload before
another attempt. A rejected or failed read does not silently advance the
expected head. Identical edit is a no-op; a new restore command appends
provenance even when text is identical. Retrying the same accepted restore
returns its original receipt without another revision.

Media removal requires confirmation of the selected filename. Confirmation
captures the media ID and one command UUID; unknown responses keep that
input and only offer exact retry. Competing edits, history actions and
selection controls remain locked until the outcome is known. Retained
references produce a specific refusal and leave the media available.
Accepted removal refreshes the live library and current-text queries.
The editor then exposes only retained history, without write or restore
controls. Closing a removed record focuses the library results when its
old row is no longer present. The message describes removal from the
library; physical object cleanup is a separate delayed worker operation.

Metadata editors expose immediate Save plus typed history/compare/restore. They do not show post
publication controls. Restore shows the affected global/localized fields and uses expected row
versions; uniqueness or missing-reference conflicts leave current data unchanged. Media text
history cannot restore a deleted file. Post restore changes its own snapshot and references only,
not the current name/bio/title of referenced authors or tags.

External link details ask for confirmation before retiring the shared link. The
command uses the shared revision visible when confirmation opens. A current
publication blocks retirement and the editor explains that the reference must
be removed or the publication withdrawn. After a lost response, Retry sends
the same command and expected revision. A committed retirement refreshes the
details, list and history, and moves keyboard focus to the result.

## Accessibility

- All functionality is keyboard reachable.
- Focus is visible and restored after dialogs/navigation.
- Icon buttons have accessible names.
- Validation errors are associated with fields and summarized after submission.
- Status is not communicated by color alone.
- Dialogs, menus, comboboxes, and tooltips follow shadcn/Radix keyboard patterns.
- Motion honors `prefers-reduced-motion`.
- Automated axe checks have zero critical or serious violations; keyboard workflows also have
  browser tests.

## Client security

- Rendered Markdown is sanitized; raw HTML is not enabled.
- External links use safe protocols and appropriate `rel` values.
- Presigned URLs are treated as secrets and never persisted in browser storage or analytics.
- GraphQL errors are displayed through stable safe codes; raw server/provider messages are not
  inserted into the DOM.
- The Content Security Policy is compatible with static assets and excludes unsafe inline script.

## Offline and caching behavior

The admin is not offline-first. Static assets may be cached, but authenticated GraphQL responses,
editor drafts, Ory flows, and presigned URLs are not stored by a service worker. TanStack Query
caches in memory only and clears on logout or principal change.

### Browser transport boundary

Use the typed browser flow client for initiation, reads and typed form submissions. The client
takes the current browser origin, uses relative `/auth` requests with same-origin cookies,
disables automatic redirects and requires JSON for form/continuation responses. A returned
form must match the flow ID of an explicit read or submission. Only known input names, types,
disabled/required flags, the CSRF value and known submit values reach the view. Provider messages
and session payloads stay out of the view model. A completed login is a cue to query GraphQL
viewer and does not establish CMS authority.

The Go gateway owns request and response limits, including its 64 KiB upstream response cap.
The client consumes these endpoints through the same origin. Browser acceptance will exercise
the transport from the built static forms, including logout and cache clearing.

### Principal and logout coordination

The admin session controller owns the GraphQL viewer observation and invokes the in-memory
cache reset on logout, confirmed session absence or a change to principal ID or role.
HTTP 401, an unauthenticated GraphQL error, and a successful nullable viewer all establish
session absence. Provider, network and malformed-reply failures stay unavailable. Among
overlapping refreshes, a newer conclusive observation supersedes older replies. An outage or
cancellation cannot suppress a valid earlier result. Starting logout fences in-flight viewer
reads because Kratos may change the browser cookie before returning a response.

The logout client validates the exact same-origin nonce URL and consumes it using a JSON
request with automatic redirects disabled. It accepts the pinned Kratos 204 confirmation
or an already absent session. The static layout owns one in-memory TanStack Query client.
The session controller clears both query and mutation caches through that client. The viewer
observation itself goes directly to GraphQL. Browser flow starts and submissions use one
origin-scoped Web Lock shared with the complete two-request logout exchange. Ordinary
flow reads do not take the lock. The admin requires Web Locks in a secure browser context
for cookie-changing operations. The session view rechecks GraphQL viewer when its tab
regains focus, so a logout from another tab clears this tab's cache at the next observation.

[Kratos v26.2.0 logout protocol](https://github.com/ory/kratos/blob/v26.2.0/selfservice/flow/logout/handler.go)


### Recovery email verification

The isolated acceptance flow enables the pinned Kratos courier and sends a synthetic
recovery email to a receiver on an ephemeral loopback port. It checks the SMTP envelope
and redeems the code from the decoded plain-text part. The local check exercises delivery
without contacting an external recipient or provider. Production SMTP configuration and
real-browser acceptance have separate verification gates.

[Kratos v26.2.0 SMTP courier](https://github.com/ory/kratos/blob/v26.2.0/courier/smtp_channel.go)

### Post media selection

Post attachment and localized SEO image use the live media library through
20-item keyset choice pages. Selection displays filename, exact-locale alt
or No translation, MIME, dimensions and byte count. Existing references use
`adminMediaFile` so reload does not depend on the selected file occurring on
the first page. Missing/deleted selections are reported explicitly without
silently clearing a stored reference. No manual media ID is required.

Attachment changes mark the shared draft dirty and require its explicit
save; SEO image changes and clearing participate in localized autosave,
equality, conflict comparison and exact retry snapshots. Choosing the same
ID leaves the draft unchanged. Clear media writes null. The backend remains
authoritative if a file disappears between browsing and saving. Metadata
writes/restore/removal invalidate selected-file cache entries across locales.
All authenticated data stays in the existing in-memory session cache. Binary
thumbnails, avatar selection and other media surfaces remain separate work.

### Author creation

The New author form binds a required CMS user, global slug and one enabled
locale with required name and optional plain-text biography. Empty biography
creates null. Avatar is optional and uses the verified live media picker;
its exact-locale summary follows the selected author language. Shared avatar
identity remains unchanged when changing locale. Creation failures distinguish
taken slug, unavailable user/avatar, denied authority and invalid input.

The form retains the command and exact input after an unknown response and
locks editing until exact retry returns a definite result. Success clears
the form/avatar, restores the registry default language, displays the stable
author ID and refreshes author choices. Input and grants are not persisted.
The linked user is currently entered as a UUID; a user directory picker and
author edit/history surfaces remain separate P04/P12 work.

### Direct image preview

Selected media references (including post/author pickers and the media text
editor) expose Preview image. Opening/refreshing requests a fresh same-origin
mediaDownload grant, then a static unoptimized Next Image reads the actual
bytes directly from the configured private storage origin. It omits CMS
cookies and Referrer, using anonymous CORS. CSP allows only that exact origin
in img-src; upload connect-src remains separately scoped. The table does not
prefetch image bodies or placeholder thumbnails.

Grant parsing rejects expired/malformed deadlines, URL credentials/fragments
and unsafe schemes. Development permits numeric loopback HTTP; production
uses HTTPS. Grant URLs stay in component memory, are not query-cached, and
are cleared/aborted on unmount. Refresh and every retry read fresh eligibility;
a previous failed URL is not reused. An already-loaded bitmap can remain
visible after grant expiry; expiry controls new S3 requests, not local pixels.

A missing file, failed grant request or image read has an explicit state and
retry. Preview does not submit/reset the metadata form or author/post draft.
The image uses exact-locale alt when available, otherwise the filename as its
preview label; No translation remains visible and no locale text is borrowed.
Images keep verified dimensions, fit narrow screens and preserve intrinsic
content. Actual browser acceptance covers response loss and S3 interruption.

### Animated GIF upload

The file picker exposes image/gif and describes the approved 1024-frame and
16,777,216 cumulative-canvas-pixel limits. MIME, dimensions, all image frames
and framing are verified by the worker before READY. The original bytes and
animation are preserved. A malformed later frame or exceeded budget fails
verification without publishing a final blob. Other image/animation formats
remain separate parity work; SVG remains excluded by the approved contract.
