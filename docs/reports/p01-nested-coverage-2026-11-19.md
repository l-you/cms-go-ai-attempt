# All-module Go coverage completeness

## What

P01.11 extends the existing native collector with actual atomic/race profiles
for handwritten coverage, security and OSV tooling. Both Task and Woodpecker
aggregate them with root unit/PostgreSQL/Ory/S3 tests and API/worker counters.
Zero-hit CLI entrypoints remain in the denominator. Runtime dependencies,
ordinary build flags, core90/all-Go80 thresholds and the three generated
exclusions are unchanged.

COMPLETE discovers root/tool modules from current Git candidates, verifies
source metadata before reads and runs native-tagged `go list` in each module.
Missing/linked selected sources, unexpected module locations and failed listing
are errors. Pin-only modules without packages are valid; an entirely empty
source set is not. Git is now a documented requirement for COMPLETE. Discovery
of a future handwritten module forces its profile collection before acceptance.

## Why

`go test ./...` stops at nested module boundaries. Previous83.8% root-only
coverage therefore did not satisfy the all-handwritten scope by itself. The
pinned reporter already aggregates module-prefixed paths correctly; expanding
collection/completeness avoids a new merger, runtime dependency or exclusion.

Fresh adversarial review found a second false pass: missing tracked nested
source could look like a pin-only module. A real Git-backed regression failed
before metadata validation and passes after it. The revised artifact had no
remaining actionable findings in the independent read-only review.

## Actual verification

The full current-tree native Task passed with56 API and19 worker counter files:

| Scope | Covered / total | Result |
| --- | --- | --- |
| Core | 943 / 971 (97.1164%) | PASS90 |
| Root only, comparison | 8513 / 10151 (83.8637%) | Partial scope |
| All handwritten modules | 8929 / 10668 (83.6989%) | PASS80 + COMPLETE |
| Nested-module addition | 416 / 517 | Included, no separate threshold |

All actual selected tests pass, including real affected/fixed scanner controls.
Omitting the actual nested coverage profile fails on its handwritten source;
removing only zero-hit source-snapshot CLI records also fails. These negatives
alter owned profile copies, never the accepted input files. Empty/malformed,
atomic-mode, linked/unexpected modules, ignored legacy/build fixtures, missing
tracked source and exact rounding/zero-total regressions pass.

The exact isolated source candidate also passes coverage-tool race, default-all
lint (zero findings), `go mod tidy -diff`, source limits and strict Woodpecker
lint. This is separate from full native coverage on the dirty working tree.
Current1568-file source snapshot, full reachable history and staged redacted
secret scans pass. Two unrelated staged GraphQL blobs remain unchanged.

Reproduce inside the matching Dev Container:

```sh
task test:coverage:native COVERAGE_RUN=/workspaces/cms-go/coverage/<fresh-run>
```

[Metadata and profile hashes](p01-nested-coverage-2026-11-19.json),
[lossless native output](p01-nested-coverage-2026-11-19-output.json).
Tool profiles are archived alongside metadata; full raw root/process profiles
remain in the recorded ignored run directory. No production data was accessed.

## Limits and next work

Hosted CI and clean-HEAD full native coverage remain unverified. File presence
is not proof against manually altered counters or missing data after SIGKILL.
Normal API/worker hashes are unchanged. No resource pass, compiler upgrade,
production action or overall CMS completion is inferred. The16MiB gate remains
FAILED and final mixed load remains unverified. The existing SDK-upgrade and
phase-order proposals still need their owner's answers. Continue bounded P02
memory investigation without investing in held large features.
