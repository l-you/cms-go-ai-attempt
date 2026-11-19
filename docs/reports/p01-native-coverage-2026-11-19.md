# Native coverage checkpoint

## What

The real unit/PostgreSQL/Ory/S3 suite ran with race detection, package parallelism1,
test parallelism2, integration+s3integration tags and atomic coverage across the
root module. Separately instrumented API and worker processes emitted56 and18
counter files. Go covdata converted both process datasets; the pinned reporter
merged them with the parent test profile. All tests passed, including actual
worker stop/restart and native persistence/provider boundaries.

The combined result is core943/971=97.1164% and all handwritten8514/10151=83.8735%.
Both unchanged thresholds pass. Full compiled-native source-file validation also
passes: Go list supplies GoFiles/CgoFiles, real ASTs identify executable bodies,
and only the three approved generated directories are excluded. Missing source,
incompatible profile mode/module, empty source sets and coverage-ignore comments
fail. Removing cmd/cms-load/main.go from the real profiles produces a nonzero
Task exit identifying that omitted file.

## Why

Unit profiles do not include child API/worker counters. Instrumenting ordinary
resource binaries would invalidate memory evidence. The new fixture selector is
opt-in through CMS_TEST_COVERAGE_DIR, substitutes only coverage/bin CMS commands,
retains arguments/environment and replaces inherited GOCOVERDIR with an explicit
owned counter directory. Without opt-in, commands remain unchanged. Worker RAM
probes reject coverage mode explicitly. SIGKILL cannot flush counters; no coverage
is claimed for killed executions. Graceful and failure exits supply real counters.

This follows official [Go integration coverage](https://go.dev/doc/build-cover).
The Go source-set check includes declaration-only files for annotation inspection,
but does not require impossible executable counters for files with no bodies.
It checks file presence, not proof that profiles could not have been manually
edited block-by-block; profiles here are fresh native Go outputs with hashes.

## Evidence and scope

[Provenance](p01-native-coverage-2026-11-19.json),
[lossless full output](p01-native-coverage-output-2026-11-19.json),
[original parent profile](p01-native-coverage-tests-2026-11-19.out.gz),
[original child profile](p01-native-coverage-processes-2026-11-19.out.gz).
The archives decode to the recorded original SHA256 values. No request payloads,
credentials or object bytes are profiling inputs. Ordinary API/worker binary
hashes match the pre-run fingerprints; instrumentation is not RAM acceptance.

These global numbers describe31c71f9 plus the larger dirty working tree and this
coverage change. They do not establish clean-HEAD global coverage. The source
commit deliberately excludes unrelated S3/browser/retention implementation.
The full native Task, dependent S3 fixture sources and global Woodpecker wiring
remain pending integration with that implementation. Existing CI core/tooling
checks remain active. Hosted CI, browser coverage, final mixed memory gate and
production are not verified by this run.

TDD: selector tests first failed for a missing package; completeness tests first
failed for undefined validateSource. Race/tooling tests and strict lint pass;
source limits and CI configuration pass. Negative omission exits201 through Task.

## Isolated source verification

Exact source tree `183ca326925d3e85ae8db4efd677e87b757b2df0` passes tooling race/strict lint,
selector race tests, separate coverage builds and selected real PostgreSQL/Ory
API/worker lifecycle cases. The owned-schema worker assertion verifies a counter
file for that exact child PID after graceful stop. Five child counter files were
observed in this isolated run. This is targeted clean-source verification, not
clean-source global90/80 acceptance.

Initial snapshot setup used a bin symlink, which Ory's OpenRoot correctly rejected;
copying the two checksum-pinned fixture executables into the snapshot resolved it.
An initial old shared-CMS worker test also failed startup: HEAD compiles schema
20261108000100 while the shared local CMS is at20261113003700. Its fail-closed
version check was retained. Verification instead uses an owned database migrated
from the snapshot's own schema. No shared schema, production data, checks or
migration history was changed to manufacture a pass. The original shared-CMS test
passed in the full current-worktree run; no test was deleted or skipped.
