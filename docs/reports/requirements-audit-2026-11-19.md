# Requirement implementation audit — 2026-11-19

Scope: all 92 stable IDs in [requirements](../specs/requirements.md), inspected against HEAD
`d7cdd94` **and the current dirty working tree**. Many referenced files are uncommitted.
This is a source/evidence inventory, not a release manifest or a passing acceptance report.
No application workload or full acceptance suite was rerun for this documentation audit.
Earlier local test records remain historical and cannot certify the whole current tree.

## What and why

Record one row per requirement so implemented primitives cannot hide missing end-to-end behavior.
Correct stale P08/P09 task descriptions without changing phase order or acceptance thresholds.
The owner-approved full functionality, final mixed load and 16 MiB gate all remain mandatory.
The [phase-order proposal](../plans/resource-gate-order-proposal.md) remains **proposed**, with no
owner answer recorded. Independent read-only audit does not authorize large downstream features.

## Reading the status

- **CODE**: concrete implementation and targeted test/configuration evidence were found. Full
  requirement acceptance is still **open**; this is not a claim that every clause passed today.
- **PARTIAL**: some clauses/primitives exist; material implementation or acceptance evidence is missing.
- **MISSING**: the required executable path was not found in inspected boundaries. Planning files
  in the evidence column show intended work, not implemented behavior.
- **UNKNOWN**: the property cannot be established until its owning workflow exists.
- **FAILED**: actual measured evidence contradicts a mandatory threshold.

Evidence links point to source and targeted tests or owning plans. File/test existence alone is
not execution proof. No count below is a completion percentage. Search projection tests are not
public search acceptance; identity crash recovery is not proof for absent paid AI workflows.

## CONT

| Requirement | Status | Evidence | Observed behavior and remaining closure |
| --- | --- | --- | --- |
| CMS-CONT-001 | CODE | [post_creation.go](../../internal/application/post_creation.go), [post_publish_api_integration_test.go](../../internal/adapters/ory/post_publish_api_integration_test.go) | Create/draft/publish/unpublish/restore/delete services and native API cases exist. Whole-product browser and final mixed-load closure remain open. |
| CMS-CONT-002 | CODE | [post_translation.go](../../internal/core/content/post_translation.go), [post_translation_test.go](../../internal/core/content/post_translation_test.go) | Valid UTF-8, PostgreSQL text and 2–10000 Unicode scalar bounds are checked; include database/API boundary reruns at final closure. |
| CMS-CONT-003 | CODE | [kind.go](../../internal/core/content/kind.go), [post_revision_schema_integration_test.go](../../internal/adapters/postgres/post_revision_schema_integration_test.go) | Named int16 kind derives at 255 scalars; schema tests exercise numeric storage and Unicode derivation. |
| CMS-CONT-004 | CODE | [post_translation.go](../../internal/core/content/post_translation.go), [post_translation_test.go](../../internal/core/content/post_translation_test.go) | LONG requires nonblank title; all titles have 100-scalar maximum. No editor-assigned kind. |
| CMS-CONT-005 | CODE | [post_drafts.sql](../../db/queries/post_drafts.sql), [post_slug_integration_test.go](../../internal/adapters/postgres/post_slug_integration_test.go) | Locale-specific slug reservation/collision rollback exists. Final delivery fixtures still need complete route coverage. |
| CMS-CONT-006 | CODE | [post_creation.sql](../../db/queries/post_creation.sql), [post_creation_sql_integration_test.go](../../internal/adapters/postgres/post_creation_sql_integration_test.go) | Creation requires explicit author IDs; shared revision relations preserve ordered authors/tags. Final UI defaults are separate META-005. |
| CMS-CONT-007 | PARTIAL | [public_posts.go](../../internal/application/public_posts.go), [references.go](../../internal/core/content/references.go) | Attachment/SEO text/media and typed Markdown references exist. Social publication intent/workflow is not connected. |
| CMS-CONT-008 | CODE | [publish.sql](../../db/queries/publish.sql), [post_publish_integration_test.go](../../internal/adapters/postgres/post_publish_integration_test.go) | First publication time is preserved on repeated publication. Complete edit/restore/unpublish lifecycle regression remains part of final acceptance. |
| CMS-CONT-009 | CODE | [public_posts.sql](../../db/queries/public_posts.sql), [post_editor_api_integration_test.go](../../internal/adapters/ory/post_editor_api_integration_test.go) | Public route joins published pointers and enabled exact locale; protected editor/history paths expose drafts separately. |
| CMS-CONT-010 | CODE | [post_draft.go](../../internal/application/post_draft.go), [post_draft_store_integration_test.go](../../internal/adapters/postgres/post_draft_store_integration_test.go) | Accepted edits use immutable revision/receipt and expected heads; stale writes/replay/rollback have targeted cases. Future AI writes remain absent. |
| CMS-CONT-011 | CODE | [post_retention.sql](../../db/queries/post_retention.sql), [post_retention_integration_test.go](../../internal/adapters/postgres/post_retention_integration_test.go) | Retention preserves manual/published/referenced revisions and newest 50 autosaves per scope. Native worker crash case exists; final rehearsal open. |
| CMS-CONT-012 | PARTIAL | [references.go](../../internal/core/content/references.go), [public_post_resolver.go](../../internal/transport/graphql/public_post_resolver.go) | Reserved token validation/extraction and references exist. Public post returns raw Markdown; locale-aware URL presentation/resolution is not implemented. |

## I18N

| Requirement | Status | Evidence | Observed behavior and remaining closure |
| --- | --- | --- | --- |
| CMS-I18N-001 | CODE | [locale.go](../../internal/core/locale/locale.go), [locale_test.go](../../internal/core/locale/locale_test.go) | Closed eight-code registry matches requirement. Recheck populated import coverage when importer exists. |
| CMS-I18N-002 | CODE | [20261113000400_post_translation_revisions.sql](../../db/migrations/20261113000400_post_translation_revisions.sql), [public_media.sql](../../db/queries/public_media.sql) | Localized canonical rows and exact locale joins exist; no locale-keyed content blob is used by inspected paths. Importer representation remains unverified. |
| CMS-I18N-003 | PARTIAL | [post_translation.go](../../internal/core/content/post_translation.go), [media_translation_commands.sql](../../db/queries/media_translation_commands.sql) | Post/metadata localized rows, heads and SEO fields exist. End-to-end editors and AI localized subjects are incomplete. |
| CMS-I18N-004 | CODE | [locale.go](../../internal/core/locale/locale.go), [public_media_integration_test.go](../../internal/adapters/ory/public_media_integration_test.go) | No implicit locale normalization/fallback; exact-locale public metadata tests include a different existing default translation. |
| CMS-I18N-005 | PARTIAL | [public_post_resolver.go](../../internal/transport/graphql/public_post_resolver.go), [p08.md](../../docs/tasks/p08.md) | No locale fallback writes found in inspected delivery paths. Presentation policy/consumer fixture for any permitted SEO-image fallback remains open; fallback is optional, not a required data duplication feature. |

## META

| Requirement | Status | Evidence | Observed behavior and remaining closure |
| --- | --- | --- | --- |
| CMS-META-001 | CODE | [author.go](../../internal/core/content/author.go), [author_create_api_integration_test.go](../../internal/adapters/ory/author_create_api_integration_test.go) | Required linked user, stable ID/slug, 32-scalar localized name, biography and optional avatar have typed/domain/native paths. Author management UI incomplete. |
| CMS-META-002 | CODE | [tag.go](../../internal/core/content/tag.go), [tag_write_api_integration_test.go](../../internal/adapters/ory/tag_write_api_integration_test.go) | Closed ASCII identifier alphabet, case-sensitive global uniqueness and required localized title exist. Tag UI missing. |
| CMS-META-003 | CODE | [link.go](../../internal/core/content/link.go), [external_link_public_read_integration_test.go](../../internal/adapters/postgres/external_link_public_read_integration_test.go) | Normalized HTTPS target, unique target and exact localized title have implementations/tests; final consumer URL resolution remains separate. |
| CMS-META-004 | CODE | [post_creation.sql](../../db/queries/post_creation.sql), [post_reference_schema_integration_test.go](../../internal/adapters/postgres/post_reference_schema_integration_test.go) | Relation foreign keys/count constraints/duplicate guards exist. Full import relation verification awaits importer. |
| CMS-META-005 | MISSING | [schema.graphqls](../../internal/transport/graphql/schema.graphqls), [p04.md](../../docs/tasks/p04.md) | No creation-defaults query/service found for latest-post authors then latest-author fallback. Current creation requires explicit author IDs only. |
| CMS-META-006 | MISSING | [public_post_resolver.go](../../internal/transport/graphql/public_post_resolver.go), [p08.md](../../docs/tasks/p08.md) | Public fields expose separate SEO media and attachment IDs. No presentation fallback to attachment or consumer acceptance fixture found. |
| CMS-META-007 | PARTIAL | [metadata_history.go](../../internal/application/metadata_history.go), [metadata_history.go](../../internal/adapters/postgres/metadata_history.go) | Typed histories, optimistic writes/restores and native tests exist for metadata. Complete author/tag/link comparison/restore UI is absent; final cross-entity acceptance remains open. |

## MEDIA

| Requirement | Status | Evidence | Observed behavior and remaining closure |
| --- | --- | --- | --- |
| CMS-MEDIA-001 | PARTIAL | [media_download.go](../../internal/application/media_download.go), [media_delete_api_integration_test.go](../../internal/adapters/ory/media_delete_api_integration_test.go) | Upload/localized metadata/logical deletion and public verified metadata/signed GET exist. Complete image-format parity and physical retention cleanup remain open. |
| CMS-MEDIA-002 | CODE | [upload.go](../../internal/core/media/upload.go), [upload_test.go](../../internal/core/media/upload_test.go) | Image MIME metadata and 20 MiB upper bound validated; worker decoder allowlist is narrower than image/* and documented separately. |
| CMS-MEDIA-003 | PARTIAL | [upload_signer.go](../../internal/adapters/s3/upload_signer.go), [media_upload_api_integration_test.go](../../internal/adapters/ory/media_upload_api_integration_test.go) | Direct signed PUT avoids API byte proxying. API memory independence across object sizes/full media mixed workload has not been demonstrated under final gate. |
| CMS-MEDIA-004 | PARTIAL | [validate.go](../../internal/adapters/raster/validate.go), [gif_integration_test.go](../../internal/adapters/raster/gif_integration_test.go) | Bounded worker stages/hash-checks and validates PNG/JPEG/WebP/GIF. GIF validates every frame under approved 1024-frame/16777216 total-pixel budget; animation/container parity for other formats remains unresolved. |
| CMS-MEDIA-005 | CODE | [upload.go](../../internal/core/media/upload.go), [media_upload_finalize_store_integration_test.go](../../internal/adapters/postgres/media_upload_finalize_store_integration_test.go) | Command-bound intent/fingerprint, deterministic object identities and finalize replay exist. Final storage race/cleanup acceptance remains open. |
| CMS-MEDIA-006 | PARTIAL | [20261113003700_media_blob_cleanup_schedule.sql](../../db/migrations/20261113003700_media_blob_cleanup_schedule.sql), [p07.md](../../docs/tasks/p07.md) | Cleanup scheduling/schema exist. No complete physical cleanup worker; object-generation/versioning contract awaits owner decision. Do not delete objects based on scheduling alone. |

## SEARCH

| Requirement | Status | Evidence | Observed behavior and remaining closure |
| --- | --- | --- | --- |
| CMS-SEARCH-001 | PARTIAL | [search.sql](../../db/queries/search.sql), [post_search_writer.go](../../internal/adapters/postgres/post_search_writer.go) | Author/tag/post projection writers exist. Public typed mixed search union/query is absent. |
| CMS-SEARCH-002 | PARTIAL | [post_search_queries_integration_test.go](../../internal/adapters/postgres/post_search_queries_integration_test.go), [p08.md](../../docs/tasks/p08.md) | Projection tests exclude draft/nonpublic revision and select exact locale. No public search endpoint acceptance yet. |
| CMS-SEARCH-003 | PARTIAL | [post_publish_write.go](../../internal/adapters/postgres/post_publish_write.go), [post_publish_store_integration_test.go](../../internal/adapters/postgres/post_publish_store_integration_test.go) | Protected publish refreshes projection in the same transaction. Canonical rebuild worker/restart proof absent. |
| CMS-SEARCH-004 | MISSING | [p08.md](../../docs/tasks/p08.md), [read_services.go](../../internal/api/read_services.go) | No ranked mixed-type search query/cursor implementation. Need deterministic score ties and pagination acceptance. |
| CMS-SEARCH-005 | CODE | [post_publish_write.go](../../internal/adapters/postgres/post_publish_write.go), [post_publish_store_integration_test.go](../../internal/adapters/postgres/post_publish_store_integration_test.go#L136), [unpublish.sql](../../db/queries/unpublish.sql#L31), [post_wide_unpublish.sql](../../db/queries/post_wide_unpublish.sql#L46), [post_delete_receipts.sql](../../db/migrations/20261113002400_post_delete_receipts.sql#L34) | Shared publication refreshes all locales; locale publication scopes one. Unpublish/delete prune rows transactionally. Final public search readback remains unavailable. |
| CMS-SEARCH-006 | PARTIAL | [20261106000600_author_search.sql](../../db/migrations/20261106000600_author_search.sql), [post_search_writer.go](../../internal/adapters/postgres/post_search_writer.go) | Generated vector/config/GIN and normal writer entity lock exist. Rebuild serialization and stale-snapshot rejection absent. |

## AUTH

| Requirement | Status | Evidence | Observed behavior and remaining closure |
| --- | --- | --- | --- |
| CMS-AUTH-001 | CODE | [authentication.go](../../internal/api/authentication.go), [browser_recovery_integration_test.go](../../internal/adapters/ory/browser_recovery_integration_test.go) | Public Kratos session/login/recovery/verification/settings adapter and browser flows exist. Production SMTP/deploy evidence remains open. |
| CMS-AUTH-002 | CODE | [kratos.json](../../deploy/ory/kratos.json), [provision_api_integration_test.go](../../internal/adapters/ory/provision_api_integration_test.go) | Registration disabled; OWNER queues private provision job. Full migration command absent; bootstrap/invitation operational closure open. |
| CMS-AUTH-003 | CODE | [auth.go](../../internal/application/auth.go), [session_mapping_integration_test.go](../../internal/adapters/ory/session_mapping_integration_test.go) | Every authentication resolves one active local mapping independently of provider traits; schema enforces mapping identity. |
| CMS-AUTH-004 | CODE | [role.go](../../internal/core/identity/role.go), [role_test.go](../../internal/core/identity/role_test.go) | Only numeric OWNER=1 and EDITOR=2 parse as valid roles; unknown/zero fail closed. |
| CMS-AUTH-005 | PARTIAL | [capabilities.go](../../internal/core/identity/capabilities.go), [editorial_command.go](../../internal/application/editorial_command.go) | EDITOR content/media/publication capability exists. Search rebuild, AI and social commands do not yet exist. |
| CMS-AUTH-006 | PARTIAL | [authority.go](../../internal/application/authority.go), [authority_api_integration_test.go](../../internal/adapters/ory/authority_api_integration_test.go) | OWNER user/role/disable guards and last-active-OWNER protection exist. Provider/system settings/destructive maintenance surfaces missing. |
| CMS-AUTH-007 | CODE | [authentication.go](../../internal/transport/graphql/authentication.go), [editorial_command.go](../../internal/application/editorial_command.go) | Transport session check plus application capability/fresh locked actor guards exist in implemented commands. Repeat matrix for every future workflow. |
| CMS-AUTH-008 | CODE | [auth.go](../../internal/application/auth.go), [session_state_integration_test.go](../../internal/adapters/ory/session_state_integration_test.go) | Inactive/missing/mismatched mapping fails closed; commands recheck current actor in transaction. Native invalidation coverage exists. |
| CMS-AUTH-009 | PARTIAL | [kratos.json](../../deploy/ory/kratos.json), [router.go](../../internal/transport/router.go) | Admin listener is loopback/private and public proxy only targets Ory public paths. Production network/reverse-proxy denial is not deployed/verified. |
| CMS-AUTH-010 | PARTIAL | [authentication.go](../../internal/api/authentication.go), [architecture_test.go](../../internal/quality/architecture_test.go) | API composes public session adapter; private identity worker performs Admin calls via durable jobs. Import command and production network route proof remain absent. |

## GQL

| Requirement | Status | Evidence | Observed behavior and remaining closure |
| --- | --- | --- | --- |
| CMS-GQL-001 | CODE | [schema.graphqls](../../internal/transport/graphql/schema.graphqls), [gqlgen.yml](../../gqlgen.yml) | Schema-first gqlgen boundary exists; handwritten application/resolver logic is outside generated files. Final full schema drift check required. |
| CMS-GQL-002 | CODE | [public_posts.graphqls](../../internal/transport/graphql/public_posts.graphqls), [schema.graphqls](../../internal/transport/graphql/schema.graphqls) | Explicit public/admin operation names and protected resolvers exist. Future search/jobs/provider contracts still need their own boundary tests. |
| CMS-GQL-003 | PARTIAL | [metadata_index.go](../../internal/application/metadata_index.go), [handler.go](../../internal/transport/graphql/handler.go) | Implemented admin indexes/history use bounded typed pagination/complexity. Public post connections and deterministic ranked search pagination absent. |
| CMS-GQL-004 | PARTIAL | [post_draft.go](../../internal/application/post_draft.go), [post_draft_store_integration_test.go](../../internal/adapters/postgres/post_draft_store_integration_test.go) | Implemented editorial/provision/authority/media commands carry command IDs and receipts. Missing jobs/AI/settings commands cannot be certified by existing replay tests. |
| CMS-GQL-005 | CODE | [post_publish_resolver.go](../../internal/transport/graphql/post_publish_resolver.go), [post_publish_race_integration_test.go](../../internal/adapters/ory/post_publish_race_integration_test.go) | Current editorial writes bind expected affected heads and typed conflict results; native competing-editor tests exist. Extend for future AI/application paths. |
| CMS-GQL-006 | CODE | [errors.go](../../internal/transport/graphql/errors.go), [errors_test.go](../../internal/transport/graphql/errors_test.go) | Expected unions and redacted generic faults/request ID exist, including approved ignored panic-argument exception. |
| CMS-GQL-007 | CODE | [selections.go](../../internal/transport/graphql/selections.go), [limits_test.go](../../internal/transport/graphql/limits_test.go) | Selection/token/body/variable budgets and POST-only nonbatch transport act before resolvers; native preauthentication budget cases exist. |
| CMS-GQL-008 | PARTIAL | [public_posts.go](../../internal/adapters/postgres/public_posts.go), [p08.md](../../docs/tasks/p08.md) | Current public post is one flat SQL query, admin reads bounded. Full relation loaders/connections and query-count regression proof are incomplete. |

## ADMIN

| Requirement | Status | Evidence | Observed behavior and remaining closure |
| --- | --- | --- | --- |
| CMS-ADMIN-001 | CODE | [next.config.ts](../../admin/next.config.ts), [static_admin_export_integration_test.go](../../internal/adapters/ory/static_admin_export_integration_test.go) | Static /admin export is served by Go with actual export/asset/404 tests. Production image/runtime closure remains open. |
| CMS-ADMIN-002 | CODE | [tsconfig.json](../../admin/tsconfig.json), [source.ts](../../tools/frontend/source.ts) | Strict TypeScript/Biome/source guards exist; Taskfile executes real checks. Current audit did not rerun those workloads; final coverage enforcement remains separate. |
| CMS-ADMIN-003 | PARTIAL | [post-markdown-field.tsx](../../admin/src/features/editor/post-markdown-field.tsx), [card.tsx](../../admin/src/components/ui/card.tsx) | Lexical is live; minimal UI primitive exists. Full shadcn/Radix primitive surfaces and accessible form composition are incomplete. |
| CMS-ADMIN-004 | PARTIAL | [markdown.ts](../../admin/src/features/editor/markdown.ts), [markdown.test.ts](../../admin/src/features/editor/markdown.test.ts) | Canonical Markdown and unsupported HTML/table preservation exist. Full supported-subset round-trip/property/adversarial cases are missing. |
| CMS-ADMIN-005 | PARTIAL | [check.ts](../../tools/frontend/check.ts), [edit-post-form.tsx](../../admin/src/features/editor/edit-post-form.tsx) | Fixed export routes exist for root/auth/account/media. Required posts/edit/authors/edit/tags/jobs/AI/users/audit screens and editor deep links are incomplete. |
| CMS-ADMIN-006 | PARTIAL | [shell.css](../../admin/src/app/shell.css), [layout.tsx](../../admin/src/app/layout.tsx) | Neutral light/dark OKLCH shell exists. Required sidebar, density and form rhythm/visual parity proof remain incomplete. |
| CMS-ADMIN-007 | CODE | [draft-autosave.ts](../../admin/src/features/editor/draft-autosave.ts), [draft-autosave.test.ts](../../admin/src/features/editor/draft-autosave.test.ts) | Three-second debounce, serialized retries and stale conflict preservation exist; browser two-tab scenario is implemented. Complete editor UX acceptance remains open. |
| CMS-ADMIN-008 | MISSING | [check.ts](../../tools/frontend/check.ts), [p09.md](../../docs/tasks/p09.md) | No jobs page showing states/attempts/failure class/progress/safe retry; upload progress alone does not satisfy this requirement. |
| CMS-ADMIN-009 | PARTIAL | [admin-appearance.ts](../../tools/frontend/admin-appearance.ts), [p12.md](../../docs/tasks/p12.md) | Skip/focus/keyboard and scoped serious/critical axe checks exist. Full WCAG 2.2 AA across all states/routes, contrast/errors/reduced motion remains unverified. |

## JOB

| Requirement | Status | Evidence | Observed behavior and remaining closure |
| --- | --- | --- | --- |
| CMS-JOB-001 | CODE | [jobs.sql](../../db/queries/jobs.sql), [job_claim_integration_test.go](../../internal/adapters/postgres/job_claim_integration_test.go) | Bounded SKIP LOCKED lease/attempt claim exists with real one-winner/commit cases. Extend claim contract to new kinds without weakening schema. |
| CMS-JOB-002 | PARTIAL | [worker_crash_integration_test.go](../../internal/adapters/ory/worker_crash_integration_test.go), [job_completion_integration_test.go](../../internal/adapters/postgres/job_completion_integration_test.go) | Identity crash/reclaim and repeated-completion rejection exist. Search/AI/social/physical cleanup workflows and their crash cases are absent. |
| CMS-JOB-003 | PARTIAL | [20261113003700_media_blob_cleanup_schedule.sql](../../db/migrations/20261113003700_media_blob_cleanup_schedule.sql), [jobs_schema_integration_test.go](../../internal/adapters/postgres/jobs_schema_integration_test.go) | Active semantic uniqueness/payload constraints exist for supported kinds. Numeric future-kind constants are not durable implementations. |
| CMS-JOB-004 | PARTIAL | [main.go](../../cmd/cms-worker/main.go), [p03-worker-resource.md](../../docs/reports/p03-worker-resource.md) | API and worker are separate processes; identity worker has measured report. Media and AI worker representative resource reports missing. |

## AI

| Requirement | Status | Evidence | Observed behavior and remaining closure |
| --- | --- | --- | --- |
| CMS-AI-001 | MISSING | [run.go](../../internal/api/run.go), [p10.md](../../docs/tasks/p10.md) | No immutable-source translation enqueue/policy/requester/target-head payload and workflow. |
| CMS-AI-002 | MISSING | [run.go](../../internal/api/run.go), [p10.md](../../docs/tasks/p10.md) | No structured translation provider or complete local output validation/placeholder/link/Markdown contract. |
| CMS-AI-003 | MISSING | [run.go](../../internal/api/run.go), [p10.md](../../docs/tasks/p10.md) | No fenced AI apply/autopublish/search/provenance transaction. Human publication is not this feature. |
| CMS-AI-004 | MISSING | [main.go](../../cmd/cms-worker/main.go), [p11.md](../../docs/tasks/p11.md) | No generated-image provider, immutable prompt policy/model record or conditional SEO revision apply. |
| CMS-AI-005 | PARTIAL | [worker_crash_integration_test.go](../../internal/adapters/ory/worker_crash_integration_test.go), [p10.md](../../docs/tasks/p10.md) | Generic fencing/outcome-unknown infrastructure exists. Paid-provider zero-SDK-retry/ambiguous-delivery request-count proof absent. |
| CMS-AI-006 | MISSING | [kind.go](../../internal/core/jobs/kind.go), [p11.md](../../docs/tasks/p11.md) | No AI-call recording/retention workflow. Cleanup-kind enum alone is not persisted provider/usage/duration/hash evidence. |
| CMS-AI-007 | MISSING | [run.go](../../internal/api/run.go), [p11.md](../../docs/tasks/p11.md) | No immutable-source SEO queue/provider/30–60 title and 100–155 description (absolute maximum160) validation/fenced apply. |
| CMS-AI-008 | MISSING | [main.go](../../cmd/cms-worker/main.go), [p10.md](../../docs/tasks/p10.md) | No executable closed translation-subject contract for post/author/tag/media; non-post optimistic row-version fences and protection of newer human edits are absent. Manual metadata translation does not satisfy AI jobs. |

## MIG

| Requirement | Status | Evidence | Observed behavior and remaining closure |
| --- | --- | --- | --- |
| CMS-MIG-001 | MISSING | [password.go](../../internal/migration/password.go), [p13.md](../../docs/tasks/p13.md) | Only credential conversion primitive exists; no read-only resumable/idempotent full extractor/import runner/checkpoints. |
| CMS-MIG-002 | MISSING | [client.go](../../internal/adapters/ory/importer/client.go), [p13.md](../../docs/tasks/p13.md) | Importer client accepts identity IDs but no full stable legacy-to-new mapping tables/runtime. |
| CMS-MIG-003 | MISSING | [p13.md](../../docs/tasks/p13.md), [operations-migration.md](../../docs/specs/operations-migration.md) | No full verification report comparing counts/locales/revisions/relations/checksums/S3 metadata, no completed rehearsal. |
| CMS-MIG-004 | CODE | [password.go](../../internal/migration/password.go), [legacy_password_integration_test.go](../../internal/adapters/ory/legacy_password_integration_test.go) | Bounded PBKDF2-to-PHC conversion and native known-password/login/rehash/duplicate-refusal cases exist. Future import must preserve this gate. |
| CMS-MIG-005 | MISSING | [p13.md](../../docs/tasks/p13.md), [password.go](../../internal/migration/password.go) | No full user extraction ordered by (created_at,id), role assignment and selected-owner report. |
| CMS-MIG-006 | UNKNOWN | [operations-migration.md](../../docs/specs/operations-migration.md), [p13.md](../../docs/tasks/p13.md) | Policy excludes sessions, but no extractor exists to prove the actual import allowlist. Require fixture containing legacy sessions with zero imported sessions. |
| CMS-MIG-007 | MISSING | [operations-migration.md](../../docs/specs/operations-migration.md), [p15.md](../../docs/tasks/p15.md) | Sequence documented only; no prepared/rehearsed freeze/final-sync/read-only/verification/write-enable procedure with execution evidence. Production actions need separate authorization. |
| CMS-MIG-008 | PARTIAL | [operations-migration.md](../../docs/specs/operations-migration.md), [p15.md](../../docs/tasks/p15.md) | Irreversible write boundary is specified. Enforced write gate and before/after rollback rehearsal absent; do not request production action before preparation is reviewable. |

## OPS

| Requirement | Status | Evidence | Observed behavior and remaining closure |
| --- | --- | --- | --- |
| CMS-OPS-001 | PARTIAL | [router.go](../../internal/transport/router.go), [authentication.go](../../internal/api/authentication.go) | Go mounts static/admin/graphql and public-only auth proxy. Actual export integration exists; production packaging/network/deployment proof missing. |
| CMS-OPS-002 | PARTIAL | [run.go](../../internal/api/run.go), [p15.md](../../docs/tasks/p15.md) | No auto-migration in API startup. Explicit production release migration workflow/rollback preparation absent. |
| CMS-OPS-003 | CODE | [readiness.go](../../internal/adapters/postgres/readiness.go), [api_role_readiness_integration_test.go](../../internal/adapters/postgres/api_role_readiness_integration_test.go) | Connection/schema revision/dirty state and restricted grants are checked. Production readiness proof remains separate. |
| CMS-OPS-004 | PARTIAL | [errors.go](../../internal/transport/graphql/errors.go), [job_failures.go](../../internal/telemetry/job_failures.go) | Structured request fault IDs/redaction and aggregate worker failures exist. Complete command/job/attempt-correlated execution logs are missing; DB audit IDs are not logs. |
| CMS-OPS-005 | PARTIAL | [api.sql](../../db/roles/api.sql), [operations-migration.md](../../docs/specs/operations-migration.md) | Separate database roles exist. Backup schedules/artifacts and CMS/Ory restore drill/runbooks are incomplete. |
| CMS-OPS-006 | CODE | [quality.yml](../../.woodpecker/quality.yml), [postgres.yml](../../.woodpecker/postgres.yml) | Only Woodpecker, pinned official images/native jobs. Local validation is historical; hosted run/full release and final resource gates are not complete. |

## PERF

| Requirement | Status | Evidence | Observed behavior and remaining closure |
| --- | --- | --- | --- |
| CMS-PERF-001 | FAILED | [p07-api-runtime-classes-2026-11-19.json](../../docs/reports/p07-api-runtime-classes-2026-11-19.json), [p07-api-runtime-classes-2026-11-19.md](../../docs/reports/p07-api-runtime-classes-2026-11-19.md) | Normal protected-read subset peak 17977344 bytes >16777216; all7000 responses correct. Final full mixed workload absent. No aggregate acceptance pass. |
| CMS-PERF-002 | PARTIAL | [protected_probe.go](../../internal/load/protected_probe.go), [memory.go](../../internal/telemetry/memory.go) | Read-subset harness reports correctness/latencies/kernel peaks/runtime classes and retains sampled maxima. Full production-shaped mix is not implemented; runtime Sys is not RSS. |
| CMS-PERF-003 | CODE | [lease_runner_test.go](../../internal/application/lease_runner_test.go), [media_upload_api_integration_test.go](../../internal/adapters/ory/media_upload_api_integration_test.go) | Synctest is used for internal timers/concurrency; native PG/Ory/S3/HTTP boundaries have real integration tests. No simulated-time replacement for full-load durability acceptance. |

## Inventory and next acceptance work

Exactly 92 unique requirement rows: CODE 39, PARTIAL 35, MISSING 16, UNKNOWN 1, FAILED 1. All remain open for complete-product acceptance.

The current hard failure is API memory. The normal runtime-class run completed 1000 warm-up +
6000 measured correct responses at target 100 req/s/concurrency20 with701 kernel samples, but
peaked at17.14453125 MiB. Older normal observations reached18,182,144 bytes. The final required
mixed workload is not covered by either record. Neither virtual Sys reductions nor binary-size
changes prove a kernel-memory improvement.

Before complete acceptance, implement the missing delivery/search/rebuild, remaining UI,
AI/provider workflows and full importer; verify every new external/crash boundary. Add actual
coverage threshold enforcement, frontend bundle reporting and full WCAG/browser matrices;
current `test:admin` runs Vitest without coverage, and no `test:admin:coverage` or
`admin:bundle-report` task exists. P12 tracks those gates. Complete backup/restore drills,
release packaging and migration/cutover rehearsal. Production access/deploy/write enablement
and push remain separately authorized actions, with no execution claimed here.

Physical blob cleanup still requires the pending object-generation/versioning contract decision.
A version/generation fence must be settled before destructive worker execution. Numeric job enums,
cleanup schedules and schema constraints do not replace these missing workflows.

## Verification of this document only

The audit author checked exact set and order against the requirement file (including I18N),
uniqueness, all referenced file paths, status inventory and the two task-drift corrections.
Independent read-only review checked all SEARCH/JOB/AI/MIG/OPS classifications; corrected AI owning-task links, explicit closure clauses and SEARCH-005 evidence. These structural checks validate the inventory, not behavior. No requirements or tests were removed,
no constraint was lowered and no missing capability was converted to a passing gate.
