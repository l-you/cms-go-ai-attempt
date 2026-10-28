# P02 resource checkpoint

What: production-built Go/gqlgen/pgx API measured against real PostgreSQL inside the existing Linux
arm64 Dev Container. Why: establish the approved stack's memory feasibility before identity/UI work.

## Actual result

Latest run: 2026-10-28 11:56:17 UTC. Raw evidence: [p02-resource.json](p02-resource.json).

| Metric | Result |
| --- | --- |
| Build | Go 1.27.3, CGO disabled, trimpath, stripped symbols/debug |
| API runtime | GOMAXPROCS 1, GOGC 25, no configured soft memory limit |
| Warm-up | 1000 successful requests in the 10-second window |
| Measurement | 6000 successful requests completed inside the 60-second window |
| Offered rate / concurrency | 100 req/s / actual maximum 20 |
| Observed rate | 99.9926 req/s including 4.445 ms final timer/scheduler overhead |
| Unexpected responses / late completions | 0 / 0 |
| Baseline RSS | 11763712 bytes |
| Warm peak | 15085568 bytes |
| Final VmHWM / RSS | 15220736 / 13545472 bytes |
| Peak ceiling | 16777216 bytes; passes with 1556480 bytes headroom |
| Final heap allocation / heap Sys | 1644904 / 7733248 bytes |
| Final released heap / runtime used | 4349952 / 9378056 bytes |
| Final goroutines / GC count | 8 / 211 |
| Measurement p50 / p95 / p99 / max | 4.500 / 9.436 / 11.523 / 15.495 ms |

A first complete-duration run also passed: peak 15310848 bytes, 7000 valid responses, maximum
concurrency 20, measurement p99 9.707 ms. The committed raw report is the second run through the
final Taskfile command; no feature or runtime policy was changed between these runs.

## Workload and accounting

The fixed mix is 25% live health, 25% real SQL/schema readiness and 50% GraphQL publicLocales
selecting code/displayName/isDefault. Every response is decoded and checked, including all eight
ordered locale identifiers and exactly the seeded default. Batches contain twenty concurrent
requests every 200 ms. All 6000 measurement requests must complete before the window deadline.
Actual elapsed-time throughput is reported separately from the fixed-window completion condition.

The runner starts only its own bin/cms-api process on loopback, validates the local database host,
port and cms name, replaces inherited CMS configuration, and reaps that process. The generator and
PostgreSQL are excluded from API counters. SIGUSR1 obtains aggregate runtime snapshots without GC.
Linux VmHWM includes warm-up and is not substituted with heap or a Go soft-limit value. Exact
16 MiB passes; one byte above it fails. Report paths are bounded by os.Root.

The client uses the standard Go HTTP transport and its default per-host idle connection policy.
This run retains connection churn rather than changing transport settings after observing memory.
Latency is reported, with no invented pass threshold.

## Other actual checkpoint checks

- task validate:foundation: formatting, strict lint/type/source/architecture, unit/race, Go build.
- task test:integration -- -race: real PostgreSQL, TCP cancellation, startup/readiness and lifecycle.
- task migration:replay: checksum and Community migration analysis/replay.
- task generate:check: sqlc/gqlgen and Atlas drift.
- task test:load:probe: the complete-duration process workload above.
- Woodpecker strict configuration lint: passes; remote execution remains unverified.

This completes the local P02 subset checkpoint. Authentication, posts, search, uploads, mutations,
worker memory and browser journeys are not covered. Ory must participate in P03's protected probe;
the complete approved feature mix remains mandatory in P14. Coverage/vulnerability/browser gates
listed as pending in CONSTRAINTS.md remain pending, never inferred from this report.
