# Project status

Last updated: 2026-11-02

## Current gate

Stage 5: implementation, P01 foundation and P02 resource feasibility verified locally; P03 identity/session and gateway work in progress.

- Capability map: approved.
- Specifications and constraints: approved on 2026-10-28; baseline `d22b1fe`.
- Owner-requested numeric-kind, metadata-history, and search refinements: recorded in ADR-0008.
- ADRs: accepted records of the approved architecture, not evidence of implementation.
- Implementation plan: approved by the explicit autonomous implementation request on 2026-10-28.
- Atomic tasks: recorded in `docs/tasks/`; task gate explicitly approved in the same request.
- Application code: Unicode post kind, strict API configuration and persisted locale registry.
- Quality: default-all Go lint, stable-all Biome, strict TS, AST source sizes and core graph checks pass.
- Schema: Atlas locale and strict CMS user mapping migrations/readers pass against real PostgreSQL.
- API: gqlgen publicLocales, request budgets, error redaction and HTTP-to-SQL cancellation pass.
- Runnable API: read-only locale/health process passes startup/query/refusal/SIGTERM and full-duration load.
- Identity: core/SQL mapping and real Ory private configuration/database isolation, native/signed-cookie sessions, actual CMS authority and gateway transport/peer quotas/native protocol pass; public runtime mount verified; native protected mapping and actual cancellation verified; runtime shared-quota exhaustion verified; protected process/resource acceptance pending.
- Admin/content/worker/importer: not started; full product acceptance remains pending.

## Working tree

- `.devcontainer/` bootstrap is committed and runtime-verified.
- Specifications, constraints, decisions, plan, status, and worklog preserve the current gate.
- `cms/` remains pinned and unmodified.

## Verified environment

The rebuilt `cms-go_devcontainer-app-1` is running. Verified inside it on 2026-10-28:

- Compose configuration parses;
- PostgreSQL `cms` and `atlas_dev` are reachable on PostgreSQL 18.6;
- Go 1.27.3 is active on Linux arm64;
- Node 26.8.1, pnpm 11.22.0, Task 3.54.0, and Atlas 1.3.0 are available.

## Next action

1. P03.02d1/d2/d3a principal, shared quota and strict auth config are verified; d3b runtime mounting is verified; execute d4 real protected endpoint acceptance.
2. Native-token and signed-cookie API mapping/coalescing/pre-auth budgets (d4a/b) are verified; d4c actual provider/SQL cancellation and runtime shared-quota exhaustion are verified; execute d4d preliminary protected process memory.
3. Complete provisioning/import and repeat the protected resource gate; retain the final P14 mix.

Woodpecker configuration is locally validated; a remote run and merge protection are unverified.
No images/containers were created or started, and no push was performed.
P02.02 verifies real SQL constraints, cancellation and generation drift. Atlas Community is pinned
locally because the preinstalled standard distribution required Pro for migration lint. The next
owner-controlled container rebuild will select Community; current work uses verified `bin/` tooling.
Short standard-runtime probes exceeded 16 MiB. One API scheduler processor + GC 25 produced
15136/15032/15044 KiB in three five-second paced runs. Complete-duration measurements now pass
for the current subset: VmHWM 15220736 bytes, no failures across 7000 requests,
maximum concurrency 20. Final-mix acceptance remains unverified. See docs/reports/p02-resource.md
and the API process runbook for every kept/rejected experiment.

Approval evidence: after the specification summary, the owner replied "так" and confirmed
continuation with "ьак". No implementation or production cutover approval is inferred from this.

The owner explicitly authorized passing the plan and task gates without further confirmations.
Production deployment/access/write enablement and Docker lifecycle remain separately controlled.
