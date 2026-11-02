# P03 private identity worker resources

Status: measured locally for the implemented identity worker. This is not full CMS/P14 acceptance.
Raw observations: [p03-worker-resource.json](p03-worker-resource.json).

What: measure an owned production-linked worker with actual PostgreSQL and native Ory.
Why: worker resources are reported separately from API16MiB, Ory, PostgreSQL and the test driver.

## Reproduction and workload

Run `task test:load:worker` inside the already-running cms-go Dev Container. It verifies native
Ory, builds CGO-disabled/trimmed/stripped cms-worker, then runs the isolated resource-tagged test.
The child worker has no race instrumentation. No Docker lifecycle or production access occurs.

Supply only CMS_ENV, dedicated worker database URI and private Ory origin. All duration defaults
remain unchanged: lease3s, idle250ms, error1s, storage3s, claim30s, provider2s and startup5s.
No GOMAXPROCS/GOGC/GOMEMLIMIT override or forced GC is used. One identity claim executes at a time.

Twenty rounds each provision an identity, synchronously disable its local CMS mapping, deactivate
it through the worker, then submit a missing-target deactivation. The latter must finish known
failure with matching job/head error2 and one attempt, not expiry or unknown. Independent Ory
GETs confirm inactive state and missing-target404; provision asserts actual mapping and history.
The 60 jobs are submitted serially; elapsed time includes idle scheduling and external test-side
verification. This is not a saturated throughput benchmark or the API100req/s/concurrency20 mix.

Five observations cover readiness and each15-job group. SIGUSR1 requests bounded private runtime
snapshots; the driver reads only the owned PID's Linux status through the strict VmRSS/VmHWM
parser. Kernel VmHWM retains peaks between observations. Heap/goroutines are point samples,
not continuous peaks. Counters are read before SIGTERM; orderly exit/fixture cleanup follows.
Runtime snapshot collection itself is included in the measured process. No public endpoint exists.

## Observed run

Started2026-11-02 22:32:11 UTC (2026-11-03 local). Go1.27.3, Linux arm64, native Ory26.2.0.

| Metric | Observation |
| --- | --- |
| Verified provision / deactivation / known failure | 20 /20 /20 |
| Workload elapsed | 26.001s |
| Baseline RSS/VmHWM | 11395072 bytes |
| Final RSS/VmHWM | 16453632 bytes =15.69140625MiB |
| Final heap allocation / in-use | 1579472 /2924544 bytes |
| Maximum sampled heap allocation | 2560792 bytes; not a continuous peak |
| Baseline / final sampled goroutines | 6 /6 |
| Final total allocation | 4048664 bytes |
| GC cycles / total pause | 1 /256001ns |
| Actual GOMAXPROCS / GOGC | 15 /100 |
| Go memory limit | unset; observed MaxInt64 |
| Unexpected polling failure events | 0 |

Binary SHA256: `be006d0a8d0ab6caf990eafd51085170d84796b9c28e2af5ebd8bcca88f74ded`.
The raw report contains only bounded resource/count/version data, no identities, URIs or secrets.
Actual default scheduling explains the approximately26s elapsed; no runtime tuning was introduced.

## Limits

This reports identity kinds9/10 only. It establishes neither long-duration leak freedom nor
resources for media, search maintenance, AI or social work. Repeat and extend when those paths
exist. Worker memory has a separate report contract; this measurement does not change or pass
the API16MiB final complete-mix gate. API runtime/resource policy remains unchanged.

The first task insertion failed YAML parsing before measurement and was repaired. Real memory
signal acceptance first failed without an observer (RED5.083s), then passed after signal handling.
Fresh review found no material lifecycle/measurement defect and suggested an independent inactive
state check; that check and exact known-failure assertions are included in the recorded final run.
