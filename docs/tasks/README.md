# Implementation tasks

Status: Approved for autonomous execution by the owner on 2026-10-28.

The owner explicitly approved the plan and task gates in the implementation request. This ledger
covers all 15 phases, including ADR-0008. Production access/deploy/write enablement and Docker
lifecycle still need separate authorization. No push is authorized.

Task commands below are implementation contracts, not claims that the commands already exist.
Create a meaningful named check before completing its task. Never count an empty test suite or
missing service as passing. File scopes list owning paths; split a task further before its
handwritten implementation exceeds about five files or three independently verifiable behaviors.
Generated outputs and the mandatory status/worklog entry are recorded alongside the owning task.

- [ ] [P01: Foundation](p01.md)
- [ ] [P02: API feasibility](p02.md)
- [ ] [P03: Identity](p03.md)
- [ ] [P04: Metadata and admin shell](p04.md)
- [ ] [P05: Post drafts](p05.md)
- [ ] [P06: Publication and history](p06.md)
- [ ] [P07: Media](p07.md)
- [ ] [P08: Public delivery and search](p08.md)
- [ ] [P09: Job durability and diagnostics](p09.md)
- [ ] [P10: AI translation](p10.md)
- [ ] [P11: Image SEO social](p11.md)
- [ ] [P12: Admin acceptance](p12.md)
- [ ] [P13: Importer](p13.md)
- [ ] [P14: Release and recovery](p14.md)
- [ ] [P15: Production cutover](p15.md)

## Execution

Current: P01.01. After every 2–3 tasks, run the available format/lint/test/build gates and record
missing later gates honestly. Update task status, actual commands/results, and next action in the
same commit. Each phase checkpoint requires its plan exit evidence and owner visibility through
status/worklog, not another approval already granted by this request.

## Completion

Keep the original full scope until every requirement has implementation and runtime evidence.
The phase index is completed only after its task and integration checkpoint evidence is recorded.
