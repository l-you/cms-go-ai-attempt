# Proposal: continue functional implementation while memory acceptance remains open

Status: Accepted by the owner on 2026-11-19. The implementation plan incorporates this decision.

Current memory ceiling is20MiB under [ADR-0012](../adr/0012-api-memory-budget-20mib.md).
The earlier16MiB reasoning below is historical; every final check remains required.

## What

Allow the already approved functional phases P04–P13 to continue in small,
verified slices while the current P02 protected-read memory gate is failed.
Keep VmHWM <=16 MiB and the complete P14 mixed workload as mandatory final
acceptance. A functional checkpoint may report passed behavior and a failed
resource check; it must never label overall acceptance as passed.

This changes the phase-order stop condition in implementation.md P02 only.
It does not approve a larger memory budget, a reduced feature set, a patched
driver, weaker checks, production access, write enablement, push or deploy.
Any later architectural/API/constraint change needs its own material decision.

## Why

The current normal API's observed peak is 18,182,144 bytes, with 7000 correct
responses at concurrency 20 and 100 req/s. The report covers the read subset,
not the final full CMS mix. The first four measured candidates failed and were removed; subsequent controlled\nexperiments also failed and were not adopted.
Mapping attribution separates substantial read-only metadata from executable
RSS; neither inittrace totals nor binary size proves reclaimable resident
memory. Further implementation remains possible, while the exact optimization
needed for the full requested product is unproven.

See ../reports/p07-api-memory-experiments-2026-11-19.md and
../adr/0010-api-runtime-memory-headroom.md.

## Verification and consequences

Continue all unit/race/native PostgreSQL/S3/Ory/browser, migration and drift
checks required by each change. Record resource failures explicitly and
continue measured probes at API checkpoints. Do not turn a failed memory
check into a green aggregate, suppress it or replace it with mocked evidence.

The material risk is additional investment before feasibility is recovered:
more capabilities can increase memory and require substantial later work.
If 16 MiB cannot be demonstrated for the complete product, the goal remains
unfinished and release/cutover stays closed until a separately approved
resolution. The owner may instead retain the current order and require the
16 MiB feasibility gate to be recovered before further large feature work.

## 2026-11-19 evidence refresh

Private CPU/allocation attribution and immutable upstream compiler controls are
recorded in ../reports/p07-api-cpu-attribution-2026-11-19.md,
../reports/p07-api-allocation-attribution-2026-11-19.md and
../reports/p07-api-garble-upstream-2026-11-19.md. New transformed compiler candidate
completed7000 correct read-subset responses but failed at21.25 MiB; its diagnostic
tradeoff was not adopted. Instrumented profile RSS is never normal acceptance.
These results do not prove16 MiB impossible, approve this proposal or replace
the required final full mix. Independent enforcement of existing quality
contracts remains available while the large-feature stop condition holds.

## Latest bounded controls and pending decision

After the all-source report fix, the last ordinary read result was18,063,360
bytes, still failed. Two additional configuration controls completed7000 correct
responses each: DB maximum1 failed at17,809,408 bytes; list workers1 failed at
18,051,072 bytes. Both were rejected and exact ordinary source/policy restored.
See ../reports/p07-api-resource-controls-2026-11-19.md. These are failing read
subsets, not final mixed acceptance or proof of a reproducible improvement.
This proposal remains unapproved and does not change the16MiB final limit.

## Owner approval, 2026-11-19

The owner explicitly approved continuing implementation with an open RAM gate.
VmHWM <=16MiB and all complete final checks remain mandatory. This approval
changes phase order only; no memory/security threshold or release boundary changes.
Earlier proposal/evidence paragraphs above describe the pre-approval state.
