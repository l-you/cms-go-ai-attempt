# Project status

Last updated: 2026-11-03

## Current gate

Stage 5: implementation, P01 foundation and P02 resource feasibility verified locally; P03 identity/session and gateway work in progress.

- Capability map: approved.
- Specifications and constraints: approved on 2026-10-28; baseline `d22b1fe`.
- Owner-requested numeric-kind, metadata-history, and search refinements: recorded in ADR-0008.
- ADRs: accepted records of the approved architecture, not evidence of implementation.
- Implementation plan: approved by the explicit autonomous implementation request on 2026-10-28.
- Atomic tasks: recorded in `docs/tasks/`; task gate explicitly approved in the same request.
- Application code: Unicode post kind, strict API configuration, persisted locale registry and copied typed identity job inputs.
- Quality: default-all Go lint, stable-all Biome, strict TS, AST source sizes and core graph checks pass.
- Schema: Atlas006 locale/CMS mappings and strict identity jobs/attempts pass real PostgreSQL. Claim/reclaim, lease/dispatch/result fences, retry and quarantine are verified; see [job persistence](runbooks/job-persistence.md).
- Identity worker: native Ory/SQL outcomes and bounded fair polling are verified. Restricted-role native workflows, explicit private configuration and read-only startup authority checks and the private executable/SIGTERM lifecycle are verified; actual kill/restart is verified; worker resources remain pending. See [worker execution](runbooks/worker-execution.md) and [worker role](runbooks/worker-database-role.md).
- API: gqlgen publicLocales, request budgets, error redaction and HTTP-to-SQL cancellation pass.
- Runnable API: public/protected API process passes startup/query/refusal/SIGTERM and full-duration current-subset load.
- Identity: native private directory create/find/deactivate and typed provider failure evidence are verified; core/SQL mapping and real Ory private configuration/database isolation, native/signed-cookie sessions, actual CMS authority and gateway transport/peer quotas/native protocol pass; public runtime mount verified; native protected mapping and actual cancellation verified; runtime shared-quota exhaustion verified; current protected-subset process/resource acceptance verified; full mix remains pending.
- Admin/content/importer: not started; private identity worker process is verified locally; claimed identity executor/lease supervision are verified; full product acceptance remains pending.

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

1. P03.03c3b2d2b6a private worker object grants and restricted-role workflows are verified locally. b6b1 private configuration/startup role checks are verified. b6b2 executable, typed reporting and normal/active-I/O SIGTERM are verified. c3c1 actual kill/restart is verified. Next c3c2: separate worker resource acceptance.
2. Complete c3c2 worker resource measurement/report; actual SIGKILL/restart and SIGTERM are verified.
3. Add owner provisioning/disablement, bootstrap/invitation and legacy password import/login/rehash; verify P03.06 API long-SQL cancellation and resource gate.
4. Keep admin/content/media/search/AI/import and final P14 mixed acceptance requirements intact. Historical component evidence remains in tasks/worklog.

Woodpecker configuration is locally validated; a remote run and merge protection are unverified.
No images/containers were created or started, and no push was performed.
P02.02 verifies real SQL constraints, cancellation and generation drift. Atlas Community is pinned
locally because the preinstalled standard distribution required Pro for migration lint. The next
owner-controlled container rebuild will select Community; current work uses verified `bin/` tooling.
Short standard-runtime probes exceeded 16 MiB. One API scheduler processor + GC 25 produced
15136/15032/15044 KiB in three five-second paced runs. The historical P02 public-subset complete-duration measurement passed: VmHWM 15220736 bytes, no failures across 7000 requests,
maximum concurrency 20. Final-mix acceptance remains unverified. See docs/reports/p02-resource.md
and the API process runbook for every kept/rejected experiment.
The native protected-subset run now passes at VmHWM 16269312 bytes (15.515625 MiB), zero errors
over 7000 requests, maximum concurrency 20. Headroom is 496 KiB; final CMS acceptance remains
unverified. See docs/reports/p03-protected-resource.md and its raw JSON.

Approval evidence: after the specification summary, the owner replied "так" and confirmed
continuation with "ьак". No implementation or production cutover approval is inferred from this.

The owner explicitly authorized passing the plan and task gates without further confirmations.
Production deployment/access/write enablement and Docker lifecycle remain separately controlled.
