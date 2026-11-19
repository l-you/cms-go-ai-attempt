# Exact Go coverage reporter checkpoint

## What

Pinned `github.com/vladopajic/go-test-coverage/v2 v2.23.0` in an isolated tooling
module, verified by the Go module checksum database. Tag source revision:
`6890500b00a7e5862e54662c04ea9fa7c799ce1e`.
API/runtime modules and ordinary API/worker build paths are unchanged.

The tool uses the reporter's real GenerateCoverageStats, Analyze and ReportForHuman
APIs with the three approved generated-directory exclusions. Core aggregates only
`internal/core/` statistics. A nonempty exact rational comparison enforces90/80
without intermediate rounding. Missing input errors propagate through Task.
Tooling imports are allowed only in `tools/coverage/`, keeping strict default-all
lint and runtime dependency rules intact. Woodpecker runs tooling regressions,
strict lint and a fresh core collection/gate; global native coverage is still pending.

## Why

The pinned upstream [MeetsTotalCoverage implementation](https://github.com/vladopajic/go-test-coverage/blob/6890500b00a7e5862e54662c04ea9fa7c799ce1e/pkg/testcoverage/types.go)
accepts zero totals and uses rounded percentages from
[CoveredPercentage](https://github.com/vladopajic/go-test-coverage/blob/6890500b00a7e5862e54662c04ea9fa7c799ce1e/pkg/testcoverage/coverage/types.go).
Thus reporter success alone cannot enforce the approved contract. Human output can
round a borderline percentage upward; the exact guard's error/exit is authoritative.
No threshold or generated exclusion was relaxed.

## Verification and limits

TDD RED: exact-threshold tests initially failed to compile with undefined
`meetsThreshold`. GREEN: race tests exercise exact80/90 boundaries,89.95/79.95
rejections, empty/generated-only/missing profiles, non-core-only input and retained
handwritten transport/entrypoint statements through the real pinned reporter.
The initial fixture used two blocks on one source line, which the reporter reconciles;
corrected it to separate valid function bodies before asserting boundary behavior.

Fresh core collection:907/971 statements=93.4088568%, PASS.
The recorded unit-only aggregate remains4144/10072=41.1437649%, correctly exits
nonzero against80%. This is NOT a complete all-handwritten acceptance result.

The reporter evaluates supplied profile entries. Full package/file completeness,
annotation exclusion prevention and coherent native/API/worker collection still
belong to P01.07b. No SIGKILL coverage, final mixed API memory acceptance, frontend
coverage, hosted Woodpecker execution or production operation is claimed here.

Exact isolated HEAD-plus-change tree `efd7bbb316d47cbe583e5eb896721283ea0d1ef9` also passes
reporter race/strict lint, core gate and CI config. Its committed core source
yields648/669=96.8609865%; this differs from907/971 in the larger dirty worktree.
Both are explicitly separate scopes; no uncommitted feature source is included.
