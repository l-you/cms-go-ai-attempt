# P02.06g: private runtime memory-class observations

**What.** Extend the existing private SIGUSR1 snapshot with six system-memory
classes, last-GC live heap, last CPU-limiter cycle, forced-GC count and the
actual heap profiling rate. **Why.** Separate runtime-managed accounting from
kernel residency before choosing further memory changes.

## Field semantics

The system classes all come from one runtime.ReadMemStats call. heapSysBytes,
stackSysBytes, spanSysBytes, cacheSysBytes, profileSysBytes, gcSysBytes and
otherSysBytes sum to sysBytes. span/cache/profile correspond to MemStats
MSpanSys/MCacheSys/BuckHashSys. These are runtime system allocations/reservations,
not per-class RSS. gcSysBytes does not measure the ELF .gopclntab/.go.type
sections. Kernel VmHWM remains the separate acceptance counter.

heapLiveBytes is the live size from the previous GC; gcLimiterLastCycle is
the last cycle on which the CPU limiter was enabled, with zero meaning never.
They are read in one metrics batch adjacent to the MemStats snapshot, so they
can describe a different GC cycle. Do not subtract them as simultaneous heap
accounting or interpret a nonzero last cycle as proof the limiter is active
at the exact observation time. heapProfileRate is the current sampling
interval, not a byte-count class. forcedGcCount records runtime.NumForcedGC.

See official [MemStats](https://pkg.go.dev/runtime#MemStats),
[runtime metrics](https://pkg.go.dev/runtime/metrics) and
[heap sampling](https://pkg.go.dev/runtime#MemProfileRate) documentation.
Absent fields in older reports are unknown, not measured zeroes. The first
normal class report predates the extra heapProfileRate field; it is preserved
without filling that missing value retrospectively.

## Verification and actual results

TDD first failed on the missing class fields and later on the missing
profiling-rate field. Real-runtime tests now assert total class accounting,
released/in-use bounds, no new forced GC and unchanged collector/scheduler
policy. The exact clean HEAD candidate with only memory.go/memory_test.go
passed the complete Go race suite and strict Go lint. The complete worktree
race and lint matrix also passed. No suppression or new dependency.

Every native run below completed all 1000 warm-up and 6000 measured requests,
zero failures, target 100 req/s, concurrency 20 and 701 kernel samples. All
failed the unchanged16,777,216-byte gate; none proves final mixed acceptance.

| Run | Maximum sampled VmHWM bytes | Measurement p99 ms | Final GC count |
| --- | ---: | ---: | ---: |
| Normal class observations | 17,977,344 | 39.001 | 2860 |
| Early memprofilerate=0 | 19,181,568 | 17.376 | 202 |
| Early memprofilerate=0 plus 8 MiB soft target | 18,190,336 | 40.149 | 3186 |

In the normal final observation, live heap was 1,826,288 bytes, heap in-use
2,908,160, collector metadata Sys 2,988,272, profiling buckets Sys 1,444,529
and last limiter cycle 2857. These are different kinds of measurement and
must not be summed into a supposed physical minimum. No inference that16 MiB
is impossible is made.

Early memprofilerate=0 reported profiling buckets Sys 4377 and sampling rate 0,
but the measured RSS ceiling still failed. Its remaining runtime headroom,
heap and GC behavior changed; removing a virtual reservation is not the same
as removing resident pages. The tighter target also failed. Both settings
were command-local experiments only; no launch, Taskfile, CI or runtime
policy change was adopted. The ordinary API build was restored and its
production flags verified. Earlier reports and failed measurements remain.

The observer still exposes no HTTP diagnostic endpoint, forces no GC,
reads no heap contents and records no identities, credentials or request
data. The native JSON snapshots were checked for typed integer counters,
exact class accounting and forcedGcCount 0. This is verified instrumentation;
API memory acceptance is still FAILED and the complete goal remains open.

Raw data: p07-api-runtime-classes-2026-11-19.json,
p07-api-no-heap-sampling-2026-11-19.json and
p07-api-no-heap-sampling-limit8-2026-11-19.json. The normal native run was
captured before the sampling-rate field was added; the later experiments
exercise that additional field. The full current worktree API/native fixtures
produced these reports; the isolated source checkpoint contains the observer
and tests only. No production access, deployment or push.
