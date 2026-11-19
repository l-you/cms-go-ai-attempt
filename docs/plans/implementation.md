# CMS implementation plan

Status: Approved for autonomous execution by the owner on 2026-10-28.

Specification baseline: `d22b1fe`, accepted by the owner in this chat. Decisions are indexed in
[ADRs](../adr/README.md). This plan covers the full rewrite and production handoff. It is not a
task checklist or authorization to execute production actions.

Owner-requested research refinements in ADR-0008 are included: numeric derived post kind,
restorable immediate metadata, and consistent all-locale search updates/rebuild.

## Delivery rules

Each phase is decomposed at the next gate into small tasks with at most about five handwritten
files, at most three acceptance criteria, named tests, dependencies, and a bounded result. A phase
below is larger than a task and must not be implemented in one commit. Track atomic tasks only
under `docs/tasks/`; do not create a competing root `tasks/` list or external tracker without a
new project decision. The owner has now approved both plan and task gates; see `docs/tasks/`.

Use TDD for domain/application behavior. Add only the schema, adapter, transport, and UI changes
required by a working path. At each checkpoint, update status/worklog with What, Why, commands,
actual results, gaps, and the next task. Every 2–3 atomic tasks run an integration/build checkpoint.
Never use an absent component, empty test set, or a mock-only suite as proof of phase completion.

Quality tooling comes first. Each newly introduced boundary acquires its enforceable checks in
the same slice: schema replay with first migration, codegen drift with first generated output,
browser tests with first UI, and complete load gate when every workload path exists.

## Dependency graph

```text
P01 quality foundation
  -> P02 real API/resource probe
  -> P03 identity + password-import proof
  -> P04 editor shell + authenticated metadata
  -> P05 post draft/autosave
  -> P06 publication/history/links
  -> P07 media verification
  -> P08 public search/delivery
  -> P09 durable worker controls
  -> P10 translation
  -> P11 image/SEO/social
  -> P12 complete admin acceptance
  -> P13 importer/rehearsal
  -> P14 release/recovery/load acceptance
  -> P15 authorized cutover
```

P09's job primitives are introduced as soon as P03/P07 need them and consolidated in P09.
P04 creates the minimal static shell needed by vertical paths; P12 completes the UI rather than
starting it from scratch. Migration source mapping begins with each persisted feature, before P13
implements the complete importer. Release configuration grows with the relevant feature.

## P01: Reproducible quality foundation

Scope: Go module and package boundaries, root Taskfile, pinned tools, strict Go/TS lint/type
configuration, generated-code ownership, architecture checks, and Woodpecker validation jobs.
Add nested agent instructions at new language/tooling boundaries.

Exit evidence: formatting/lint/type/unit/race commands execute meaningful checks; deliberate
invalid fixtures prove size/type/import rules fail. `default: all` starts with no undocumented
exclusions. Document currently unavailable later-stage checks without a fake green aggregate.
Remaining tool versions are verified against official release/security sources during breakdown.

Dependencies: approved plan and atomic task gate. Likely areas: repository configs, `admin/`,
`internal/`, `.woodpecker/`, documentation. No production domain feature is needed to prove tooling.

## P02: Real API resource feasibility

Scope: strict config, health endpoints, pgx connection/pool, one seeded sqlc read through gqlgen,
bounded request handling, production build, and Linux process memory measurement.

Exit evidence: real PostgreSQL, generated artifact drift checks, malformed/oversized/deep GraphQL
rejection, cancellation, readiness/schema failure, and baseline/mixed-subset RSS report. Record
both offered and achieved request rates and all errors. Re-run after real Ory integration in P03.
The subset is an early risk probe; the final workload remains mandatory in P14.

Dependencies: P01. Areas: `cmd/cms-api`, `internal/transport`, `internal/adapters/postgres`,
`db/`, load-test tooling. Owner decision2026-11-19 permits P04-P13 functional
implementation to continue while early RAM acceptance remains failed. Continue measured
probes and report failures explicitly. VmHWM <=16MiB under the complete P14 workload
and every final quality/recovery check remain mandatory before acceptance/release.
See [accepted phase-order decision](resource-gate-order-proposal.md).

## P03: Identity and credential migration proof

Scope: Ory configuration/schema, CMS user mapping, OWNER/EDITOR policy, browser login/recovery,
session validation, exact-origin controls, local disablement, and private identity jobs. Add the
minimal durable job/attempt primitives and worker composition required for those jobs.

Exit evidence: real Ory login/session/recovery/provision/deactivate flows; missing mapping,
revocation, disabled-user and role matrix tests; public-network denial for Ory Admin. Synthetic
legacy PBKDF2 import verifies both login and rehash through the pinned Ory release. Partial
provisioning recovers without duplicate identities. RSS is measured with real protected reads.

Dependencies: P02. Areas: identity core/application, Ory/PostgreSQL adapters, worker, identity
config, integration fixtures. S3/Ory service configuration may be written; the user starts/rebuilds
the required local services. No agent container lifecycle action is implicit in this phase.

## P04: Minimal static admin and metadata

Scope: static Next export, semantic style tokens, shadcn shell, typed GraphQL fetch/cache, login
flow UI, authors, tags, and external links. Preserve required author-user links, global tag names,
localized titles, HTTPS targets, and explicit author-default query. Introduce typed immutable
metadata history, immediate save, and optimistic restore without drafts.

Exit evidence: exported shell served by Go, real-browser login/logout, metadata CRUD and locale
editing, immutable history/restore, stale-row conflicts, keyboard navigation, and read boundaries. CSS follows
pinned legacy examples without bringing in Payload runtime. GraphQL operation types regenerate.

Dependencies: P03. Areas: `admin/`, metadata use cases/adapters/schema, integration/browser tests.

## P05: Localized post drafts and autosave

Scope: canonical Markdown validation/reference tokens, derived kind, split global/local revisions,
creation defaults, typed edit commands, idempotency, Lexical editor, and three-second autosave.

Exit evidence: numeric kind mapping and 254/255 Unicode boundaries; Markdown round trips; create/save and
duplicate command behavior; expected-global/locale conflicts; one in-flight autosave; two-editor
conflict UI. DB rejects cross-post/locale pointers and duplicate relation order. No silent fallback.

Dependencies: P04. Areas: post core/application, revision SQL, GraphQL, editor, browser fixtures.

## P06: Publication, revisions, and relations

Scope: per-locale publish/unpublish, shared-revision publish scope, immutable history, restore,
retention, stable first publication timestamp, slug reservations/redirects, SEO, links, and delete.

Exit evidence: two-locale/two-editor publish races, global change visibility, retained history
restore, published/manual retention, autosave pruning, locale slug collision/redirect, and public
draft exclusion. Transactions include projection/audit/idempotency updates. UI shows shared-field
scope before publish and stops on stale expected pointers.

Dependencies: P05. Areas: post/relation commands, PostgreSQL, public GraphQL, history/publish UI.

## P07: Verified media lifecycle

Scope: direct signed S3 upload, asynchronous verification, bounded image handling, independent
media metadata, shared blobs, attachment/avatar/SEO selection, delayed deletion, and cleanup.

Exit evidence: actual S3-compatible upload/head/copy/read/delete; 20 MiB limit, false MIME,
truncation, excessive pixels, URL expiry/replay, verification/copy race, interruption, repeated
finalize, and multiple media records sharing a blob. Every retained-reference delete is rejected.
API memory does not grow with upload body size; validation is worker-owned. Admin reports progress
and editable-text history/restore; text history cannot resurrect deleted object bytes.

Dependencies: P03 job primitives and P06 references. Areas: media core/application, S3/PostgreSQL,
worker, upload UI. Stable object versions/conditional operations must bind verification to copied
bytes on the selected storage provider.

## P08: Locale-aware public delivery and search

Scope: typed post/author/tag search union, transactional projections, generated stored vectors,
all-locale refresh on shared publish, rebuild serialization, deterministic cursors and
filters, bounded loaders, resolved content links, sitemap/feed lists, media/CDN presentation.

Exit evidence: requested-locale isolation, missing-translation behavior, multilingual fixtures,
ranking/cursor stability, source projection rebuild equality, author/tag edits, query counts,
deleted/unpublished exclusion, rollback on projection failure, global-publish/rebuild races,
consistent result snapshots, and public redaction. Consumer-shaped contract fixtures
exercise published content without changing repositories outside cms-go.

Dependencies: P06–P07. Areas: projection SQL, search/public use cases, GraphQL, contract fixtures.

## P09: Durable job controls and diagnostics

Scope: consolidate all job kinds, leases, heartbeats, retries, cancellation, dispatch markers,
semantic locks, outbox consumption, redacted audit/AI views, and admin job controls.

Exit evidence: real PostgreSQL claim races, worker kill/restart, stale owner rejection, duplicate
effects prevention, pre/post-dispatch cancellation, and `OUTCOME_UNKNOWN` visibility. Synctest
covers internal scheduling only. A lease expiry cannot silently repeat a paid effect.

Dependencies: P03/P07 worker infrastructure, P08. Areas: job core/application/adapters, worker,
GraphQL and diagnostics UI. Check durable control behavior before adding provider generations.

## P10: Typed AI translation

Scope: versioned prompts/structured output, POST/AUTHOR/TAG/MEDIA payloads, immutable source and row
version checks, locally derived numeric post kind, all eight locales, auto-publish parity, manual
override provenance, and job UI.

Exit evidence: fixed multilingual fixtures preserve code/placeholders/link IDs; malformed,
missing, overlong, stale and conflicting output is rejected. Published-source translation updates
only the expected target. No SDK automatic retry. Contract fixtures verify adapter requests;
controlled real-provider smoke requires credentials/cost authorization and records model/policy.

Dependencies: P09. Areas: translation policy/application, OpenAI adapter, worker, locale/editor UI.

## P11: AI images, SEO, and social intent

Scope: SEO title/description generation, prompt/image calls, base64 validation through media,
conditional SEO revision, encrypted retention/cleanup, social publication intent and outcomes.

Exit evidence: length/schema validation, paid dispatch loss, stale result, image/object crash
recovery, no remote image URL fetching, bounded worker memory, retention expiry, and redacted
logs. Social dispatch cannot claim success without provider evidence or republish accidentally.
Preserve legacy social state during import even when provider credentials are not configured.

Dependencies: P07/P09/P10. Areas: provider adapters, generation/social use cases, media pipeline,
worker, AI controls. Keep each workflow in separate atomic tasks and commits.

## P12: Complete admin acceptance

Scope: close every admin route/action, revision compare/conflict, locale coverage, user roles,
AI/audit/job views, dark/light themes, responsive layout, accessibility, static routing, and CSP.

Exit evidence: full browser journeys on desktop/mobile, keyboard-only operation, zero serious or
critical axe findings, supported Markdown corpus, logout/principal cache clearing, static export
served by production Go, no production Node runtime. Measure per-route bundle sizes and record
the initial ratchet before release. No capability is counted complete from API tests alone.

Dependencies: P04–P11. Areas: admin features/tests, asset serving, browser fixtures, documentation.

## P13: Complete import and rehearsals

Scope: read-only extraction, users/hashes, authors/tags, media/objects, current and historical
posts/locales/relations/SEO/social/AI metadata, stable mapping, checkpoints, quarantine/reporting.

Exit evidence: anonymized production-shaped fixture imports, repeated import, interrupted phase
resume, changed-source incremental import, canonical hashes/counts/object checks, no source
writes, deterministic owner, and authenticated/public smoke. Reports enumerate every supported
entity and all anomalies. Rehearsal uses explicit access to snapshots and storage.

Import starts metadata history from the actual source snapshot. It never invents earlier changes
for legacy collections that did not record revisions.

Dependencies: P03 credential proof and all persisted features through P12. Areas: importer,
legacy read adapter, fixtures, reports and migration runbooks. Pin the legacy revision; any need
to advance it returns to source review rather than silently changing the gitlink.

## P14: Release, recovery, and full acceptance

Scope: complete Woodpecker DAG, pinned production image, SBOM/provenance/scans, release artifacts,
backup/restore, observability, key rotation, stuck jobs, unknown outcomes, and cutover runbooks.

Exit evidence: all constraints and requirement IDs mapped to passing checks; codegen/migration
replay and upgrade fixtures; real Ory/S3/PostgreSQL integration; production static admin build;
full 10-second warm-up plus 60-second 100 req/s/concurrency-20 request mix with `VmHWM <= 16 MiB`.
Record offered/achieved rate, request counts, errors, p50/p95/p99, goroutines, GC, heap and RSS.
Worker memory has a separate report. Backup restore drill proves authenticated read recovery.

Dependencies: P12–P13. Areas: CI/release/deploy config, load harness, operational reports/runbooks.
No deploy or image lifecycle action is performed without the owner's required authorization.

## P15: Authorized production cutover

Scope: follow the accepted single-cutover runbook with a production-shaped final rehearsal,
current backups, legacy write freeze, final import, verification with new writes disabled,
explicit owner approval, new-write enablement, and observation.

Exit evidence: timestamped release/import/backup reports; smoke of login/content/locales/media/
search/jobs; recorded approval at write enablement; observation results; legacy retained read-only.
Before new writes, rollback restores legacy routing. After new writes, use separately approved
reconciliation. Repository completion alone never claims production cutover.

Dependencies: P14 and explicit production access/deployment authorization. Operational execution
is not covered by plan approval. Changes to external consumer/deployment repositories require
separate scope authorization; document those exact handoffs before cutover.

## Requirements coverage

| Requirement group | Owning phases | Acceptance evidence |
| --- | --- | --- |
| CMS-CONT-001–012 | P05–P06 | command, SQL, browser and history tests |
| CMS-I18N-001–005 | P04–P08, P10, P13 | locale/projection and import fixtures |
| CMS-META-001–007 | P04, P06–P08 | metadata history/restore, defaults, relations and SEO |
| CMS-MEDIA-001–006 | P07, P11, P13 | actual S3 lifecycle and restore references |
| CMS-SEARCH-001–006 | P08 | typed results, all-locale refresh, rebuild races and vectors |
| CMS-AUTH-001–010 | P03–P04, P12–P14 | Ory/browser/matrix/private-network checks |
| CMS-GQL-001–008 | P02–P12 | schema drift, budgets, commands and query counts |
| CMS-ADMIN-001–009 | P04–P12 | static build, browser, round-trip and axe reports |
| CMS-JOB-001–004 | P03, P07, P09–P11 | crash/lease/dispatch integration evidence |
| CMS-AI-001–008 | P10–P11 | fixtures, provider smoke, stale and retention tests |
| CMS-MIG-001–008 | P03, P13, P15 | credential proof, import/rehearsal/cutover reports |
| CMS-OPS-001–006 | P01–P03, P14–P15 | release/network/backup/restore/CI evidence |
| CMS-PERF-001–003 | P02–P03, P09, P14 | Linux load and internal-concurrency reports |
| CONSTRAINTS.md | each phase, P14 | actual named gates, exceptions and final audit |

## Risks and decision triggers

| Risk | Early evidence and response |
| --- | --- |
| 16 MiB cannot fit selected stack | P02/P03 profile real process; keep gate red; owner decides changes |
| Password format/Ory incompatibility | P03 real import/login/rehash fixture before importer investment |
| Global/locale publication races | P05/P06 adversarial transactions and two-editor UI checks |
| Replayed upload changes verified bytes | P07 version/conditional-copy test against selected S3 service |
| AI duplicates paid effects | P09 dispatch/lease failure tests before generation work |
| Legacy unusual rows/history | per-feature source audit; P13 quarantine and per-entity report |
| External blog requires API adaptation | P08 consumer-shaped fixtures; explicit external-repo handoff |
| CI/local services unavailable | prepare config; user provisions services; record missing evidence |

## Scope and estimates

This is a complete CMS replacement, not a one-session scaffold. Atomic task estimates are assigned
after plan approval from actual file scope. Do not commit to a calendar date before P02/P03
feasibility and one measured end-to-end feature. Report completed capabilities and remaining gates
instead of equating generated code volume or green unit tests with product readiness.

## Approval and next gate

Review this concrete phase order, early feasibility checks, acceptance evidence, and external
handoffs. After owner approval, create the atomic task ledger with exact commands and paths,
review its coverage, and obtain the task gate approval required by repository workflow.
