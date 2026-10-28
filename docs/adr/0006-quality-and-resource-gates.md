# ADR-0006: Strict quality checks and measured resource limits

Status: Accepted with the specification baseline `d22b1fe` on 2026-10-28.

## Context

The owner values strict code and database contracts, predictable memory use, and repeatable
verification. A short load test is practical; virtual time cannot prove real I/O durability.

## Decision

Use golangci-lint `default: all`, strict TypeScript/Biome, documented size limits, blocking tests,
codegen drift, integration checks, and Atlas replay. Exceptions require isolated evidence and owner
approval under `CONSTRAINTS.md`; no failing feature silently lowers its quality bar.

Woodpecker is the CI provider. Taskfile invokes tools directly; official images/native plugins are
pinned. Release artifacts include a non-root Debian Trixie image, SBOM, provenance, and reports.

The Linux production API must meet `VmHWM <= 16 MiB` after 10 seconds of warm-up and 60 seconds of
the specified mixed workload at target 100 req/s and concurrency 20. Report achieved throughput,
errors, latency, and memory; a request generator that misses its offered load cannot pass silently.
Worker, Ory, database, and storage memory are separately attributed. `testing/synctest` covers only
internal timing/concurrency.

## Alternatives

- Gate idle heap or set `GOMEMLIMIT`: neither proves process peak RSS under load.
- Exclude authenticated traffic: misses required Ory and editorial behavior.
- Mock all service boundaries: cannot establish SQL/S3/Ory correctness or migration durability.
- Defer performance to release: discovers a foundational incompatibility too late.

## Consequences

Measure a small real vertical path early and repeat with the full feature set. Early subset
measurements are diagnostic only; final acceptance uses the complete mix. Failure stays visible
until fixed or an explicit separate constraint decision is accepted.

## Contracts

[Constraints](../../CONSTRAINTS.md) and [operations](../specs/operations-migration.md).
