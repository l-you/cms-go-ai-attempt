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
URL-backed state. Pagination uses server cursors. Bulk actions are excluded until their atomic and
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

Metadata editors expose immediate Save plus typed history/compare/restore. They do not show post
publication controls. Restore shows the affected global/localized fields and uses expected row
versions; uniqueness or missing-reference conflicts leave current data unchanged. Media text
history cannot restore a deleted file. Post restore changes its own snapshot and references only,
not the current name/bio/title of referenced authors or tags.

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
or an already absent session. The static UI must coordinate logout with login and recovery
and connect the reset callback to the query cache.

[Kratos v26.2.0 logout protocol](https://github.com/ory/kratos/blob/v26.2.0/selfservice/flow/logout/handler.go)


### Recovery email verification

The isolated acceptance flow enables the pinned Kratos courier and sends a synthetic
recovery email to a receiver on an ephemeral loopback port. It checks the SMTP envelope
and redeems the code from the decoded plain-text part. The local check exercises delivery
without contacting an external recipient or provider. Production SMTP configuration and
real-browser acceptance have separate verification gates.

[Kratos v26.2.0 SMTP courier](https://github.com/ory/kratos/blob/v26.2.0/courier/smtp_channel.go)
