# API process and early resource feasibility

The API serves public locales and health, nullable CMS viewer, the bounded Ory browser gateway
and OWNER identity provisioning. The private worker completes the Ory identity and CMS mapping.
Static administration, credential import and content operations remain pending.

Run `task build:api` inside the existing Dev Container. It builds `bin/cms-api` with Go 1.27.4,
CGO disabled, trimmed paths and stripped debug/symbol tables. Supply the required `CMS_` settings
from the configuration runbook. Database values stay in environment/mounted secrets, never CLI
arguments. Supply a restricted API login created from db/roles/api.sql. The process checks
Atlas revision and the effective API role before binding the listener. HTTP readiness uses
the schema probe. See [API database role](api-database-role.md).

HTTP has a 5-second body/header read budget, 30-second idle timeout, configured execution deadline
plus 5-second write allowance and an 8 KiB configured header budget. SIGTERM/interrupt first marks
readiness draining, then allows 5 seconds for active requests. A missed shutdown deadline forces
connection close/cancellation and is returned as an error. Owned Ory-public/gateway transports close after HTTP drain, then pool cleanup follows.
Live health remains independent of storage; readiness does not contact providers or workers.

The process accepts SIGUSR1 from an authorized local process owner and emits one bounded
`api.memory` JSON event with a typed `snapshot`. It contains heap alloc/in-use/Sys/released,
runtime Sys-minus-released, total allocation, GC count/pause, goroutines, current processors,
GC percentage and Go soft limit. It does not force GC, expose a URL, dump heap/stack/content or
substitute runtime counters for kernel RSS. pprof remains disabled. Observer registration is
complete before listening, and shutdown unregisters the signal and joins the observer goroutine.

API-only runtime defaults are one Go scheduler processor, GC percentage 25 and a 9.5 MiB
runtime-managed memory target. Explicit standard `GOMAXPROCS`, `GOGC` and `GOMEMLIMIT`
overrides remain supported, but must pass the unchanged process memory gate. These defaults
do not change host resources or worker settings. The soft target is not proof of RSS compliance;
only actual kernel measurements count. See [ADR-0010](../adr/0010-api-runtime-memory-headroom.md)
and [all experiments](../reports/p04-tag-history-resource.md). Earlier measurements below
used their recorded runtime policy and remain historical evidence.

`task build:api` and Woodpecker build the static API with
the tags `nopgxregisterdefaulttypes,nethttpomithttp2` and `-gcflags=all=-l`.
Disabling inlining reduces file-backed API memory in the measured protected-read
workload. See [ADR-0010](../adr/0010-api-runtime-memory-headroom.md).
Typed PostgreSQL queries use server-described
parameter OIDs, which avoids pgx's default Go-type registration. The API listener uses HTTP/1.1
behind TLS termination, and its Ory clients use custom HTTP/1.1 transports. Ingress can still
serve HTTP/2 to callers. The private worker build retains its existing flags.
[pgx type registration](https://pkg.go.dev/github.com/jackc/pgx/v5@v5.11.0/pgtype#hdr-Reducing_Compiled_Binary_Size) · [Go HTTP/2 build tag](https://go.dev/src/net/http/omithttp2.go)

## Early experiments, not the final acceptance workload

Linux arm64, real PostgreSQL, production linking flags, fresh API process for each run. Parent
Node load generation is excluded from API `/proc/<pid>/status`. All child processes stopped via
SIGTERM with exit zero. Inputs were real locale queries and live/ready reads with body invariants.

| Short scenario | API VmHWM KiB | Outcome |
| --- | ---: | --- |
| 1000 requests, concurrency 20, unpaced 340 ms burst | 20600 | Exceeds budget; much faster than target rate |
| 500 requests / 5 s, waves of 20, standard runtime | 19844 | Exceeds budget at 100 req/s |
| Same, GC 25 only | 17968 | Improved but insufficient; not kept alone |
| Same, one scheduler processor only | 16984 | Improved but insufficient; not kept alone |
| Same, one processor + GC 25, external environment | 14768 | Short candidate passes |
| Same, GC 25 + 8 MiB soft limit, default 15 processors | 18820 | Rejected: 589 GC cycles, 11% reported GC CPU |
| Same, binary defaults, three fresh runs | 15136 / 15032 / 15044 | Reproducible short candidate below 16384 |

Built-in GC traces showed the standard runtime using 15 processors with live heap around or below
1 MiB. The combined scheduler/GC setting reduces allocator and GC headroom for this small process;
it preserves all request validation, SQL and concurrency. Official Go guidance distinguishes
runtime memory limits and heap from RSS: [GC guide](https://go.dev/doc/gc-guide).

These five-second subsets are not the required 10-second warm-up + 60-second gate and contain no
posts/search/authenticated mutations. P02.06 must record achieved throughput, correctness,
latencies, kernel peak and runtime metrics. P14 must repeat the complete approved feature mix.
The 16 MiB limit remains unchanged; later features cannot inherit a claim of acceptance from here.

What: real executable lifecycle and a measured small-process runtime candidate.
Why: establish storage/startup/cancellation and memory feasibility before expanding CMS features.

## Reproducible P02 load gate

Run `task test:load:probe` in the existing cms-go Dev Container with its local DATABASE_URL.
The task builds the production-flags API, grants an ephemeral restricted API role in the local
CMS fixture, and runs the Go generator for 10 seconds of warm-up and 60 seconds of measurement. There is no flag to reduce duration/rate/concurrency.
Only postgres/127.0.0.1/::1 on port 5432 with database cms is accepted; query host overrides fail.
Do not point this tool at production or use it to start containers.

The generator owns a loopback-bound child, validates every mixed response, captures private runtime
snapshots and reads only that child's Linux status. It stops/reaps the child after the run. JSON is
written to docs/reports/p03-api-provision-resource.json after measurement. Standalone
`go run ./cmd/cms-load` takes an explicit restricted local CMS_API_DATABASE_URL and writes the
same current report. Setup failures preserve recorded evidence.
Unsuccessful responses, late completions, unavailable counters, startup/shutdown errors or peak
above 16 MiB return failure. The gate checks the startup, warm-up and final kernel observations.
A lower later reading cannot hide an earlier observed peak. Ctrl-C cancels the generator
and its child.

See [actual checkpoint](../reports/p02-resource.md) for measured scope and remaining gates.
Woodpecker runs the same Go runner after its real PostgreSQL integration suite; its remote result
is unverified until an authorized push/run. The full-product task test:load is still pending.

Implementation references: [Linux process status](https://man7.org/linux/man-pages/man5/proc_pid_status.5.html),
[HTTP transport](https://pkg.go.dev/net/http#Transport), [bounded file roots](https://pkg.go.dev/os#Root),
and [synctest](https://pkg.go.dev/testing/synctest). Virtual time tests only internal cancellation;
real HTTP, PostgreSQL and process memory run on actual time.

## Protected runtime composition

Startup checks schema and API role, then constructs the public session verifier, local user
reader and gateway. GraphQL shares the gateway SessionRead quota. The JobSubmit bucket allows
a burst of three and refills one token every six seconds per socket peer. Each authorized
provision call consumes a token, including replays and conflicts, before opening its transaction. Anonymous viewer
does not invoke auth ports; actual provider outage yields AUTH_UNAVAILABLE for private data while
public selections and PG readiness still work. No Admin origin enters API configuration/wiring.

The exact Router replaces ServeMux. Encoded/alternate/raw/absolute/dot/double-slash paths reject
rather than being cleaned or redirected; only GraphQL, exact health paths and central allowlisted
auth method/path pairs dispatch. Body-bearing root rejections close before headers, avoiding Go
implicit slow-body draining. Existing HTTP header/read/write/deadline budgets remain active.

Actual process tests observe anonymous null, safe private/provider failure, gateway mounting,
public/ready survival, path denials, private memory snapshots and SIGTERM exit. The binary
adapter graph is checked against only PostgreSQL/sqlgen and Ory public session packages. This
is complemented by actual successful native-provider protected reads and the separate current-subset resource report; the full CMS gate remains pending.

## Protected process resource probe

Run task test:load:auth for the actual native Ory/restricted PostgreSQL/signed-cookie profile.
The task writes docs/reports/p03-protected-provision-resource.json. The earlier provisioning
checkpoint passed at 15.309 MiB VmHWM with 7,000 correct responses at concurrency 20.
The P04 translation build passed twice with the lean build tags. Its maximum independent
sample was 15.65 MiB. [P04 measurements](../reports/p04-author-translation-lean-samples.json) See the
[provisioning resource report](../reports/p03-api-provision-resource.md). P03.06 and P14
cover later API slices and the final workload.

## Continuous kernel observation (P02.06d)

The parent load runner now reads only its owned API PID every 100 ms,
including startup readiness, warm-up and measurement. Reports add sampling
with count and maximum.peakBytes / maximum.rssBytes in bytes. These are
independent maxima across observations, not one simultaneous snapshot.
The observer is stopped and joined before the API exits. A missing/invalid
counter fails the gate; no per-sample history is retained in memory.

Use the largest kernel peak across sampling.maximum and baseline/warm/final.
A lower final value cannot discard a higher sampled value. Runtime snapshots
and the unchanged 16 MiB ceiling remain separate. Sampling does not force GC
and cannot claim to catch every sub-100 ms transient. Existing historical
reports without sampling retain their original, narrower observation scope.

The current protected-read run recorded 701 samples, 7000 correct responses
and 18,067,456 bytes peak (17.23046875 MiB), so resource acceptance is FAILED.
See ../reports/p07-media-gif-protected-sampled-2026-11-19.json. This is not the
final media/mutation workload. An eight-entry parse-cache experiment failed
and was reverted; neither cache nor runtime defaults changed.

## Runtime class accounting (P02.06g)

Private api.memory snapshots additionally expose stack/span/cache/profiling/
collector/other Sys classes. With heapSysBytes they sum to sysBytes from one
MemStats read; runtimeUsedBytes remains sysBytes minus heapReleasedBytes.
These counters include runtime-reserved virtual memory and are not class RSS.
The gcSysBytes class is separate from ELF function/type metadata mappings.

heapLiveBytes describes the previous GC's marked heap. gcLimiterLastCycle
records the last cycle on which the CPU limiter was enabled, not whether it
is currently active. Those metrics can be from an adjacent cycle and must
not be subtracted as simultaneous accounting. heapProfileRate reports the
actual sampling interval, while forcedGcCount detects forced GC. The
observer sets none of those policies and still forces no collection.

Older reports missing these keys have unknown values, not measured zeroes.
The actual native JSON/accounting checks and three failed kernel results
are in ../reports/p07-api-runtime-classes-2026-11-19.md. Profiling-rate/soft-
target experiments were rejected; the existing API runtime defaults remain.
The 16 MiB final kernel gate and full mixed workload are unchanged.

### All recorded kernel observations (P02.06n)

**What.** New reports expose maximumObserved after periodic sampling has stopped
and joined. It combines baseline/warm/final kernel snapshots and sampling.maximum.
**Why.** The final observer can exceed the last periodic sample; an earlier sample
can exceed Final. Use the largest included VmHWM, never whichever source is lower.
RSS/peak maxima may come from different reads and have no synthetic timestamp.
The existing individual counter/error gates remain authoritative; a partial report
with a small maximum is not acceptance. Old raw reports have no new field and
are never backfilled as if freshly measured. See
[actual normal probe/reporting tests](../reports/p07-api-report-maximum-2026-11-19.md).
No normal API memory/runtime policy changed; final16 MiB/full mix remains mandatory.
