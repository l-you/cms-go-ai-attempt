# P03 protected API resource feasibility

Status: passed locally for the current read subset. This is not full CMS/P14 acceptance.
Raw observations: [p03-protected-resource.json](p03-protected-resource.json).

What: measure an owned production API process with actual native Ory, restricted PostgreSQL and
an actual signed browser session. Why: public-only measurements do not account for authentication.
Ory, PostgreSQL and the load generator run outside API process memory accounting.

## Reproduction

Inside the already-running cms-go Dev Container, run `task test:load:auth`. It checks the pinned
Ory executable, builds the API with CGO disabled, trimmed paths and stripped symbols, then runs
the resource-tagged native fixture. The fixture creates only owned local identities/mappings/
roles/database and supplies the cookie in its HTTP client. The current task writes
p03-protected-provision-resource.json. This report records the earlier run. No production data or session value is persisted in the report.

The workload is fixed: 10-second warm-up plus 60 seconds, waves of 20 every 200 ms (100 req/s).
Each group of four requests contains one live health, one ready health, one complete public
locale query and one viewer query. Every viewer must return the expected CMS UUID and EDITOR.
Anonymous null, wrong role/ID and GraphQL errors fail. There are 1750 protected reads among
7000 total requests. Real time/I/O is used; no synctest, forced GC or HTTP profiling endpoint.

## Observed run

Started: 2026-11-02 11:58:33 UTC. Go 1.27.3, Linux arm64.

| Metric | Observation |
| --- | --- |
| Warm-up | 1000/1000 correct; zero failures |
| Measurement | 6000/6000 correct and completed within the 60 s window |
| Maximum client requests in flight | 20 |
| Actual measurement elapsed | 60.004447002 s |
| Achieved measurement rate | 99.9925888793 req/s |
| Measurement p50 / p95 / p99 | 4.255920 / 9.075383 / 12.944802 ms |
| Maximum measurement latency | 21.909184 ms |
| Baseline RSS / VmHWM | 11882496 bytes |
| Warm VmHWM | 16019456 bytes |
| Final RSS / VmHWM | 16269312 bytes = 15.515625 MiB |
| Limit / remaining headroom | 16777216 bytes / 507904 bytes (496 KiB) |
| Final heap allocation / in-use | 1893408 / 2859008 bytes |
| Final goroutines / total GC cycles | 36 / 188 |
| Total GC pause | 7.818799 ms |
| Actual GOMAXPROCS / GOGC | 1 / 25 |
| Go memory limit | unset; observed MaxInt64 |

Kernel /proc status measures the owned PID. SIGUSR1 provides the private bounded runtime
snapshot; it does not expose a public endpoint. The API stops before fixture teardown. Post-run
owned CMS-user/role/database counts are 0/0/0.

## Limits and follow-up

The margin is small. Posts, search, media signing, administration and future API features must
repeat the gate; this result cannot establish the final workload. Provisioning/password-import
and the P03.06 rerun remain pending, as do the complete P14 mix and full coverage/release gates.
The previous P02 public-only report is retained unchanged.

The initial attempted task invocation failed before load because a Taskfile insertion was
corrupted; it was repaired and parsed before this actual run. The Go test timeout includes
setup/owned cleanup headroom; it does not extend the fixed 70-second workload. The resource tag
keeps long probes out of routine unit/integration runs, while normal strict lint includes the tag.

## P03.06 rerun on 2026-11-06

The production-linked API with authority mutations ran under a restricted PostgreSQL login
with real Kratos v26.2.0 and the same protected read workload. It returned 7,000 of 7,000
expected responses, including 6,000 in the measurement window. Maximum concurrency was 20,
achieved rate was 99.996 req/s and p95/p99 latency was 5.775/8.497 ms. Kernel VmHWM was
16,531,456 bytes (15.766 MiB) against the 16 MiB limit. The remaining margin was 240 KiB.

Separately, the standalone API canceled an executing PostgreSQL user lookup on client
disconnect and request deadline. The test observes the query in PgSleep, checks that the
lookup stops before removing the fixture delay, then verifies the next authenticated read.
The load run used the ordinary schema and excludes test delay and write traffic. The final
P14 mix remains required.

[Raw P03.06 observations](p03-protected-sql-cancel-resource.json)
