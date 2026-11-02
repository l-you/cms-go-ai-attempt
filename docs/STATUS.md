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
- Application code: Unicode post kind, strict API configuration, persisted locale registry and copied typed identity job inputs.
- Quality: default-all Go lint, stable-all Biome, strict TS, AST source sizes and core graph checks pass.
- Schema: Atlas locale and strict CMS mapping plus typed identity jobs/attempt schemas pass against real PostgreSQL; queued/reclaim, heartbeat and successful-completion fences are verified; dispatch marking and atomic provision mapping/success are verified at Atlas 20261102000500; active known/uncertain failure completion and second-lock success/heartbeat/dispatch fences are verified; claimed identity execution and bounded supervision with a separate worker pool are verified locally; polling/process remains pending.
- API: gqlgen publicLocales, request budgets, error redaction and HTTP-to-SQL cancellation pass.
- Runnable API: public/protected API process passes startup/query/refusal/SIGTERM and full-duration current-subset load.
- Identity: native private directory create/find/deactivate primitives are verified; core/SQL mapping and real Ory private configuration/database isolation, native/signed-cookie sessions, actual CMS authority and gateway transport/peer quotas/native protocol pass; public runtime mount verified; native protected mapping and actual cancellation verified; runtime shared-quota exhaustion verified; current protected-subset process/resource acceptance verified; full mix remains pending.
- Admin/content/worker process/importer: not started; claimed identity executor/lease supervision are verified; full product acceptance remains pending.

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

1. P03.02d protected runtime and d4 current-subset resource evidence are verified locally; P03.03a numeric job values/lifecycle is verified; P03.03b1 strict identity job/attempt schema is verified; b2a atomic queued claim and b2b expired-undispatched reclaim are verified; b2c after-lock heartbeat/successful completion is verified; P03.03c1 after-lock dispatch marking is verified; c2 typed identity inputs are verified; private directory create/find/deactivate is verified; c3a atomic result/mapping application is verified; c3b1 claimed native executor is verified; c3b2a terminal storage is verified; c3b2b heartbeat/dispatch second-lock proof is verified; c3b2c bounded lease runner is verified; execute c3b2d provider error/retry policy and remaining worker scheduling and c3c actual process/restart acceptance.
2. Add private provisioning/disablement and legacy password import/login/rehash; repeat the P03.06 resource gate.
3. Keep admin/content/media/search/AI/import and the final P14 mixed acceptance requirements intact.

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
