# Proposal: continue functional implementation while memory acceptance remains open

Status: Proposed; requires owner decision. The current implementation plan remains in force.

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
not the final full CMS mix. Four measured candidates failed and were removed.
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
