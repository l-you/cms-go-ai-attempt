# P02.06k: owned CPU attribution and rejected collector control

**What.** Measure the existing private memory observer's serialization, then
capture an owned experimental API CPU profile through actual native Ory,
restricted PostgreSQL and HTTP. Test one unprofiled classic-GC control.
**Why.** Identify actual CPU work before choosing another resource change;
allocation counts, CPU samples, binary bytes and Linux RSS are distinct evidence.

Status: no production source, observer, runtime/collector flag, CI or constraint
change retained. Current API16 MiB/full CMS mixed acceptance remains open/failed.
This investigates the current dirty source tree at HEAD e0e0cac, not a release.
The large-feature stop condition and unanswered phase-order proposal remain in force.

## Observer comparison: rejected before production change

A temporary test-only LogValuer projects every24 existing Memory JSON fields
as typed slog attributes. The direct existing/candidate benchmark uses real
stdlib JSON handlers with io.Discard and current API no-inlining compiler policy:

```text
go test -run '^$' -bench '^BenchmarkMemoryLoggingProbe$' -benchmem -count=3 \
  -gcflags=all=-l ./internal/telemetry
```

The current formatter used384–385 bytes/op,2 allocations and1297–1396 ns/op.
The typed projection used1216–1217 bytes/op,2 allocations and1824–1945 ns/op.
It is not an allocation improvement; no production LogValue implementation was
added. This test-only formatting benchmark is not HTTP/resource acceptance.
Its complete [output](p07-api-memory-observer-benchmark-2026-11-19.txt) and
[temporary source](p07-api-memory-observer-benchmark-source-2026-11-19.go.txt)
are retained; the owned .go file was removed. No runtime telemetry fields changed.

## Private experimental CPU capture

Use a Go `-overlay` copy of cmd/cms-api/main.go in a private container temporary
directory, adding runtime/pprof StartCPUProfile after configureRuntime and
StopCPUProfile on exit. The output is exclusively created mode0600 in a mode0700
owned directory. No project source is edited, no HTTP diagnostic endpoint is added,
no heap contents/request/credential data are captured, and local-only symbolization
avoids remote lookup. `pprof -tags` produced zero bytes: no sample labels recorded.
Raw CPU stack/function/count data stays in that private container directory;
its exact path/hash/size, overlay hashes and build metadata are in
[control provenance](p07-api-cpu-controls-2026-11-19.json). It is not exported as
production diagnostics or committed as a raw binary profile.

```text
CGO_ENABLED=0 go build -overlay=<owned-overlay.json> -trimpath \
  -tags=nopgxregisterdefaulttypes,nethttpomithttp2 -gcflags=all=-l \
  -ldflags='-s -w' -o <owned-profile-api> ./cmd/cms-api
go tool pprof -symbolize=local -top -nodecount=45 <owned-profile-api> <owned-cpu-profile>
go tool pprof -symbolize=local -top -cum -nodecount=45 <owned-profile-api> <owned-cpu-profile>
```

The unchanged native resource fixture completed1000 warm-up and6000 measured
correct responses, zero failures,100 req/s target/concurrency20 and701 samples.
Its actual memory assertions failed. This binary includes instrumentation:
its18,350,080-byte observed VmHWM is **not** normal API acceptance or a candidate
optimization result. The instrumentation adds code/state and can perturb CPU/GC.
See [explicitly non-acceptance raw report](p07-api-cpu-profiled-not-acceptance-2026-11-19.json)
and [original test output](p07-api-cpu-profiled-native-2026-11-19.json).
HeapProfileRate remained0 in its runtime snapshots; no allocation-sampling profile
or forced-GC observation was enabled by this experiment.

## CPU observations and limits

[Flat output](p07-api-owned-cpu-top-2026-11-19.txt) and
[cumulative output](p07-api-owned-cpu-cumulative-2026-11-19.txt) record5.22 seconds
of weighted CPU samples over70.04 seconds. This is statistical CPU weight from
that process, not a direct wall-clock utilization/heap-retention measurement.

| Function/path | Sample CPU | Kind |
| --- | ---: | --- |
| runtime.scanObjectsSmall | 0.42 s /8.05% | flat |
| runtime.tryDeferToSpanScan | 0.36 s /6.90% | flat |
| runtime.gcBgMarkWorker | 1.62 s /31.03% | cumulative |
| runtime.gcAssistAlloc | 1.10 s /21.07% | cumulative |
| gqlgen executor.parseQuery | 0.81 s /15.52% | cumulative |
| gqlparser validator.ValidateWithRules | 0.63 s /12.07% | cumulative |

Cumulative paths overlap and must not be summed. GC scanning and repeated
query parsing/validation are visible costs; neither their CPU share nor the
profile alone explains resident metadata bytes or proves a reclaimable RSS amount.
The previously rejected bounded query-cache experiment already reduced allocation
without meeting16 MiB; this profile does not silently reinstate that cache.

## Unprofiled classic-collector control: FAILED

Installed official Go source has GreenTeaGC=true by default and retains the
nogreenteagc flag with a separate runtime/mgcmark_nogreenteagc.go implementation.
Based on observed scanning paths, build an uninstrumented temporary control:

```text
CGO_ENABLED=0 GOEXPERIMENT=nogreenteagc go build -trimpath \
  -tags=nopgxregisterdefaulttypes,nethttpomithttp2 -gcflags=all=-l \
  -ldflags='-s -w' -o <owned-classic-api> ./cmd/cms-api
```

Build info confirms the flag and all unchanged production settings. Its file
size remains13,762,720 bytes; that number is not an RSS result. The actual native
Ory/PostgreSQL/HTTP fixture completed1000+6000 correct requests, failures0 and701
samples, but maximum observed VmHWM was **18,243,584 bytes =17.3984375 MiB**,
above16,777,216. Measurement p99 was41.092325 ms. The Go test exited1 on unchanged
memory/pass assertions. No collector override was retained.
[Raw resource report](p07-api-classic-gc-2026-11-19.json),
[test output](p07-api-classic-gc-native-2026-11-19.json), and actual binary build
metadata/hashes in the control provenance preserve the result.
No paired statistical improvement/regression or full mixed-workload claim is made.

## Restoration and gate

Both owned native runs used automatic restoration traps. SHA256 comparisons
confirm the current ordinary API exactly matches both saved ordinary binaries,
and the pre-existing default resource report matches both saved reports exactly.
Those hashes are retained in control provenance. Unlike a rebuild across VCS
revisions, these are actual byte comparisons. Project main.go, Memory capture and
observer logic remain unchanged; only owned temporary source was removed.

All new results are investigative artifacts, not complete implementation or passing
P14 acceptance. No mocks replace native I/O, no required assertion/limit was changed,
no production action/push/container lifecycle operation occurred. No full suite
rerun is claimed for this source-unchanged outcome. Further optimization must show
an actual unprofiled kernel result, preserve functionality and retain failures.

## Independent review

Fresh-context review found a retained-evidence gap for the two restoration
backups. Provenance now records each run's saved paths, separately computed
hashes and exact byte comparisons. No additional material issue was found in
reviewed project artifacts; the reviewer could not independently inspect
private container files or installed Go source. Cross-model review skipped:
autonomous context.
