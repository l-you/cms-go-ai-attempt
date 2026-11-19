# Requirements

This document defines testable behavior. Requirement IDs are stable and must be referenced by
tests, implementation tasks, and migration evidence.

## Content

- **CMS-CONT-001**: An authenticated editor can create, autosave, edit, publish, unpublish,
  restore, and delete a post.
- **CMS-CONT-002**: A post translation contains canonical Markdown content between 2 and
  10,000 Unicode scalar values.
- **CMS-CONT-003**: Content below 255 Unicode scalar values is `SHORT`; content at or above
  255 is `LONG`. Persist `post_kind` as `smallint` (`1 SHORT`, `2 LONG`), mapped to a named Go
  integer type. Go derives it from validated target content; neither editors nor AI assign it.
- **CMS-CONT-004**: A non-empty title of at most 100 Unicode scalar values is required for
  `LONG` content and optional for `SHORT` content.
- **CMS-CONT-005**: Each locale has its own required slug. A slug is unique within that locale.
- **CMS-CONT-006**: A post has one or more explicit authors and zero or more tags.
- **CMS-CONT-007**: A post may reference one attachment, one SEO image, SEO title and
  description, internal posts, external links, and social publication intent.
- **CMS-CONT-008**: `first_published_at` is assigned once on first publication and never moved
  by later edits or restores.
- **CMS-CONT-009**: Public queries return published revisions only. Authenticated administration
  queries may return drafts and revision history.
- **CMS-CONT-010**: Every accepted content change creates an immutable revision and uses
  optimistic concurrency against the expected current revision.
- **CMS-CONT-011**: Published and manual revisions are retained permanently. Unreferenced
  autosave-only revisions may be pruned after the newest 50 per post and per translation.
- **CMS-CONT-012**: Internal Markdown links are stored as `micro_post://<uuid>` and external
  links as `external_link://<uuid>`; presentation resolves them to locale-aware URLs.

## Localization

- **CMS-I18N-001**: Supported locales are `en-US`, `uk-UA`, `de-DE`, `hi-IN`, `ja-JP`,
  `ru-RU`, `fr-FR`, and `es-ES`.
- **CMS-I18N-002**: Localized values are rows keyed by `(entity_id, locale)`, never dynamic
  columns or locale-keyed JSON blobs.
- **CMS-I18N-003**: Posts, authors, tags, media text, external-link titles, SEO text, drafts,
  and published pointers support locale-specific values where legacy behavior was localized.
- **CMS-I18N-004**: Missing translations remain explicit. The API never silently substitutes
  content from another locale unless the field contract names a fallback.
- **CMS-I18N-005**: Locale fallback may be used for presentation-only SEO image selection; it
  must not write duplicated values.

## Authors, tags, links, and SEO

- **CMS-META-001**: Authors have a stable ID, globally unique slug, required linked CMS user,
  localized name of at most 32 Unicode scalar values, localized biography, and optional avatar.
- **CMS-META-002**: Tags have a stable ID, globally unique ASCII identifier matching
  `[A-Za-z0-9_]+`, and a required localized display title.
- **CMS-META-003**: External links have a stable ID, globally unique normalized HTTPS target URL,
  and a required localized title.
- **CMS-META-004**: Relation tables reject duplicates and missing targets with database
  constraints.
- **CMS-META-005**: Post creation defaults reproduce legacy convenience: authors from the most
  recently updated post, falling back to the most recently updated author. The API returns these
  defaults; the create mutation still receives explicit author IDs.
- **CMS-META-006**: SEO image presentation falls back to the attachment when no explicit SEO
  image exists, without persisting duplicate state.
- **CMS-META-007**: Author, tag, external-link, and editable media metadata changes become visible
  immediately and atomically append typed immutable history. These entities have no draft/publish
  workflow. Editors can compare and restore metadata using optimistic concurrency; restore creates
  a new revision and revalidates current uniqueness and references.

## Media

- **CMS-MEDIA-001**: Authenticated editors can upload, localize metadata, read, and delete image
  media; public users can read finalized media metadata and objects.
- **CMS-MEDIA-002**: Uploads accept image MIME types only and enforce a 20 MiB object limit.
- **CMS-MEDIA-003**: Browser-to-S3 transfer is direct. API RSS must not scale with object size.
- **CMS-MEDIA-004**: Finalization verifies object existence and expected metadata, then queues
  bounded worker validation of content signature, MIME type, dimensions, and pixel count. Media
  remains unavailable until worker verification succeeds.
- **CMS-MEDIA-005**: Object keys are deterministic and collision-resistant. Repeating finalize
  with the same command is idempotent.
- **CMS-MEDIA-006**: Unfinalized uploads and unreferenced generated objects are recoverable and
  removed by a documented retention job.

## Search

- **CMS-SEARCH-001**: Public search returns a typed union of published posts, authors, and tags in
  the requested locale. It indexes post title/content, author name/bio, and tag identifier/title.
- **CMS-SEARCH-002**: Search never exposes drafts or content from another locale.
- **CMS-SEARCH-003**: Publication updates the search projection transactionally. A rebuild job
  can reproduce the projection entirely from canonical tables.
- **CMS-SEARCH-004**: Search ranking and cursor ordering are deterministic.
- **CMS-SEARCH-005**: Publishing a shared post revision updates the projections of all its
  published locales in the same transaction. Locale publication changes only that locale unless
  the command also publishes shared fields. Unpublish/delete removes affected public rows.
- **CMS-SEARCH-006**: Search vectors are database-generated from same-row canonical projection
  text with an explicit search configuration. Rebuild serializes with normal writers per entity
  and cannot replace newer data with an older snapshot.

## Identity and authorization

- **CMS-AUTH-001**: Ory Kratos owns identities, password credentials, recovery, verification,
  login flows, and browser sessions.
- **CMS-AUTH-002**: Self-service registration is disabled. An owner or private migration command
  provisions identities.
- **CMS-AUTH-003**: CMS maps one Ory identity to one active CMS user and one role.
- **CMS-AUTH-004**: Roles are the closed set `OWNER` and `EDITOR`.
- **CMS-AUTH-005**: `EDITOR` preserves legacy authenticated capabilities for content, media,
  publishing, search rebuild, AI jobs, and social jobs.
- **CMS-AUTH-006**: Only `OWNER` manages users, roles, provider configuration, destructive
  maintenance, and system settings.
- **CMS-AUTH-007**: The GraphQL boundary authenticates the Ory session, and the application layer
  independently authorizes every command.
- **CMS-AUTH-008**: Disabled users and stale identity mappings fail closed.
- **CMS-AUTH-009**: The Ory Admin API is never exposed through the public reverse proxy.
- **CMS-AUTH-010**: The API binary has no Ory Admin client or network route. Owner provisioning
  creates a durable job; only a private worker or migration command may call Ory Admin.

## GraphQL

- **CMS-GQL-001**: gqlgen schema files are the public contract. Generated files contain no
  domain or authorization logic.
- **CMS-GQL-002**: Public and administration operations are explicitly separated in the schema.
- **CMS-GQL-003**: Lists use typed filters, bounded cursor pagination, deterministic ordering,
  and a hard maximum page size.
- **CMS-GQL-004**: Every state-changing mutation accepts a UUID `commandId` and is idempotent.
- **CMS-GQL-005**: Editing mutations accept the expected global and/or translation revision IDs
  for every pointer they can move and return a typed conflict result rather than overwriting newer
  work.
- **CMS-GQL-006**: Expected domain failures use typed result unions. Unexpected failures use a
  stable generic error and a server-side request ID.
- **CMS-GQL-007**: Query complexity, depth, aliases, input size, upload metadata, and batch size
  are bounded before resolver execution.
- **CMS-GQL-008**: Resolver execution has no unbounded N+1 reads.

## Administration application

- **CMS-ADMIN-001**: The administration application is a Next.js static export and requires no
  Node.js process in production.
- **CMS-ADMIN-002**: All source is strict TypeScript. JavaScript source and `any` are forbidden.
- **CMS-ADMIN-003**: UI primitives use shadcn/ui. Rich text editing uses Lexical.
- **CMS-ADMIN-004**: Canonical persistence is Markdown. Lexical JSON is an optional disposable
  cache and must round-trip through the supported Markdown subset.
- **CMS-ADMIN-005**: Fixed routes and query parameters support static export; runtime-dependent
  Next.js middleware, route handlers, and Server Actions are forbidden.
- **CMS-ADMIN-006**: The visual language follows the existing neutral OKLCH administration UI
  without importing Payload runtime code.
- **CMS-ADMIN-007**: Post editing autosaves after three seconds of inactivity and presents an
  explicit conflict screen when the expected revision is stale.
- **CMS-ADMIN-008**: Jobs expose state, attempts, failure class, progress, and safe retry actions.
- **CMS-ADMIN-009**: The application meets WCAG 2.2 AA for keyboard operation, focus, labels,
  contrast, errors, and reduced motion.

## Jobs and AI

- **CMS-JOB-001**: Durable jobs live in PostgreSQL and are claimed with bounded leases using
  `FOR UPDATE SKIP LOCKED`.
- **CMS-JOB-002**: A crashed worker cannot lose a job or apply a successful result twice.
- **CMS-JOB-003**: Duplicate active jobs for the same semantic resource are prevented by a
  database constraint.
- **CMS-JOB-004**: API and worker are separate processes. The worker is excluded from the API
  20 MiB gate and has its own measured report.
- **CMS-AI-001**: Translation jobs reference an immutable source revision, target locale, prompt
  policy version, requester, and expected target revision.
- **CMS-AI-002**: Translation uses strict structured output for allowed fields and then validates
  lengths, required fields, placeholders, link tokens, and Markdown round-trip locally.
- **CMS-AI-003**: A valid AI translation of a currently published source is published immediately,
  matching legacy behavior. Stale or invalid results never replace current content.
- **CMS-AI-004**: AI image generation reads an immutable translation revision, records prompt
  policy and model, validates returned bytes, stores by content hash, and conditionally creates a
  new revision with that SEO media.
- **CMS-AI-005**: Paid generation requests disable SDK automatic retries. Ambiguous delivery or
  response loss becomes `OUTCOME_UNKNOWN` and requires an explicit retry decision.
- **CMS-AI-006**: AI call records retain provider request ID, model, policy version, usage,
  duration, hashes, sizes, and error class. Full prompts and outputs have a bounded, explicit
  retention policy and are not logged by default.
- **CMS-AI-007**: Editors can queue SEO title and description generation from an immutable
  translation revision. Accepted title output is 30–60 Unicode scalar values; description output
  is 100–155 with an absolute maximum of 160. Applying it creates a new revision and never
  overwrites newer work.
- **CMS-AI-008**: Translation subjects are a closed typed set: post, author, tag, and media.
  Jobs never accept arbitrary collection or field names. Non-post results use optimistic row
  versions and never overwrite a newer human edit.

## Migration and cutover

- **CMS-MIG-001**: Migration is repeatable, resumable, and idempotent; it never mutates the legacy
  PostgreSQL database or legacy S3 objects.
- **CMS-MIG-002**: Stable mapping tables record every legacy-to-new identifier.
- **CMS-MIG-003**: Import verification compares counts, locale coverage, revisions, relations,
  checksums, and S3 object metadata.
- **CMS-MIG-004**: Legacy Payload PBKDF2 credentials are converted to an Ory-compatible PHC value
  and verified by a known fixture before production import.
- **CMS-MIG-005**: The first user ordered by `(created_at, id)` receives `OWNER`; every other user
  receives `EDITOR`. The report names the selected owner.
- **CMS-MIG-006**: Active sessions are not migrated.
- **CMS-MIG-007**: Production uses one cutover: freeze legacy writes, final sync, enable new CMS
  read-only, verify, then explicitly enable writes.
- **CMS-MIG-008**: Enabling new writes is the irreversible boundary. Before it, routing may return
  to legacy without data reconciliation.

## Operations and quality

- **CMS-OPS-001**: Production serves `/admin` static assets and `/graphql` from the Go API and
  proxies `/auth` only to the Ory public endpoint.
- **CMS-OPS-002**: Database migrations are an explicit release step and never run on API startup.
- **CMS-OPS-003**: Readiness requires database connectivity and the expected schema revision.
- **CMS-OPS-004**: Structured logs include request, command, job, and attempt IDs without secrets
  or full content bodies.
- **CMS-OPS-005**: CMS and Ory databases have separate roles, backups, and restore verification.
- **CMS-OPS-006**: Woodpecker is the only CI provider. Workflows use pinned official images and
  native plugins without GitHub Actions, Bash wrappers, or config-extension dependencies.
- **CMS-PERF-001**: After a 10-second warm-up, the Linux API process stays at or below 20 MiB
  `VmHWM` during a 60-second mixed workload at 100 requests/second and concurrency 20.
- **CMS-PERF-002**: The benchmark reports error rate, p50/p95/p99 latency, `VmHWM`, goroutines,
  GC count, heap, `Sys`, and released memory. Only `VmHWM` is the RSS gate.
- **CMS-PERF-003**: `testing/synctest` is used only for deterministic in-process concurrency and
  time. Real PostgreSQL, S3-compatible storage, Ory, and HTTP load remain real integration tests.
