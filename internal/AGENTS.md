# Go service rules

Read root AGENTS.md and CONSTRAINTS.md first. Run project commands in the matching Dev Container.

- Core production packages import only standard library and other core packages.
- External-package tests may use Testify; it must not enter production core imports.
- Use named integer domain types and explicit stable constants for closed sets.
- Application packages own authorization, transactions, idempotency, and orchestration.
- Adapters and GraphQL types stay outside core. Resolvers only map and call use cases.
- Use root Taskfile test/lint commands and record actual RED/GREEN evidence in the task/worklog.
- Keep handwritten Go files at most 400 lines and functions at most 80 physical lines.
- Match the pinned legacy behavior/history and accepted specifications before porting a feature.
