# Operations, verification, migration, and cutover

This document defines release evidence and recovery boundaries. A green unit suite alone is not
production readiness.

## Development environment

The Dev Container is based on Debian Trixie and pins Go 1.27.3, Node 26.8.1, pnpm 11.22.0,
Task 3.54.0, Atlas 1.3.0, and PostgreSQL 18.6 for development. Project commands run only inside the
matching container.

The current bootstrap starts PostgreSQL only. S3-compatible storage and Ory are added with their
integration slices after the specification and plan gates. Containers and images are never
started, rebuilt, or replaced by an agent without explicit user authorization.

## Build artifacts

The release produces:

- a statically linked or minimal dynamically linked `cms-api` binary;
- a `cms-worker` binary;
- a `cms-migrate`/import binary;
- the verified Next.js static export;
- one minimal non-root Debian Trixie production image containing required binaries and assets;
- Atlas migration files and checksums;
- an SBOM, provenance, test reports, and memory/load report.

The runtime image has no Node.js, compiler, package manager, migration-on-start behavior, shell
workflow dependency, or embedded secrets.

## Task commands

Taskfile is the human and CI command contract. Planned command groups are:

- `task format:check`;
- `task lint`;
- `task typecheck`;
- `task generate` and `task generate:check`;
- `task test` and `task test:race`;
- `task test:integration`;
- `task migration:replay`;
- `task build`;
- `task test:load`;
- `task validate` as the complete local gate.

Tasks invoke tools directly. Bash wrapper scripts and hidden configuration-extension chains are not
part of the command contract.

## Woodpecker pipeline

The required DAG is:

```text
workflow/config validation
  -> formatting + Go/TypeScript lint + type checks
  -> generated-artifact drift
  -> unit tests
  -> race/concurrency tests
  -> PostgreSQL + S3 + Ory integration tests
  -> migration replay and upgrade fixture
  -> admin and Go builds
  -> API memory/load gate
  -> production image and release metadata
```

Use pinned official images and native Woodpecker plugins, including the native Buildx plugin.
There are no GitHub Actions workflows. Secrets are scoped to release steps and unavailable to pull
request workflows from untrusted sources.

## API resource gate

The production `cms-api` binary runs on Linux with production flags and a small fixed pgx pool.
The gate records the baseline before load, warms for 10 seconds, then runs 60 seconds at a target
100 requests/second with concurrency 20.

The deterministic request mix is:

- 30% public post list;
- 25% public post by locale/slug;
- 15% locale-aware search;
- 10% author/tag filtered list;
- 10% authenticated admin list;
- 5% authenticated lightweight mutation against disposable fixtures;
- 5% readiness/liveness.

The harness uses fixed seeded data large enough to exercise pagination and relations. It rejects
unexpected status codes and validates small response invariants so cached error pages cannot pass.

Hard gate: Linux `/proc/<pid>/status` `VmHWM` is at most 16 MiB. The report also records RSS samples,
heap, `Sys`, `HeapReleased`, GC count/pause, goroutines, request count, error rate, and latency
percentiles. `GOMEMLIMIT`, heap metrics, PSS, container totals, or a single idle sample do not
substitute for `VmHWM`.

If the gate is not achievable with the required stack, the result remains red until the owner
approves a documented constraint change with measurements. The threshold is never relaxed inside
the same feature change that fails it.

The worker runs a separate translation/image workload and receives a separate measured report.
It is not included in or hidden behind the API budget.

## Test strategy

- Core: table/property tests for all invariants and state transitions.
- Post kind: numeric mappings, 254/255 Unicode boundaries, translated content crossing the kind
  boundary, and rejection of a mismatching SQL value; edit/AI schemas do not accept derived kind.
- Metadata: immutable history and current-row atomicity, immediate visibility, optimistic restore,
  uniqueness/reference conflicts, and no secret-bearing snapshots.
- Application: TDD use-case tests with strict in-memory fakes at ports.
- PostgreSQL: real PostgreSQL integration tests for queries, constraints, isolation, leases, and
  migration replay.
- GraphQL: schema snapshots plus transport tests for authorization, limits, typed failures, and
  N+1 query counts.
- Search: global publish refreshes all published locales, drafts remain excluded, metadata rename
  and restore update only the owning entity, and concurrent rebuild cannot overwrite a newer
  revision. Injected projection failure rolls publication back; multi-statement reads use one
  consistent snapshot. Assert the vector is a stored generated column with GIN indexing.
- Ory/S3: real service integration in CI, not mocks as final evidence.
- Admin: unit/component tests plus real-browser keyboard, conflict, login, and Markdown round-trip
  flows.
- Migration: anonymized fixture export/import, repeat import, interruption/resume, and verification.
- Concurrency: `testing/synctest` only for deterministic internal timers/goroutines; real databases
  and HTTP remain outside synctest.

## Observability

API and worker use standard-library `slog` JSON with stable event names. Required correlations are
request ID, command ID, job ID, and attempt ID. User/content IDs appear only when operationally
needed and permitted; no content bodies or secrets are logged.

Initial metrics are bounded counters, gauges, and histograms for HTTP, database pool, job states,
leases, provider outcomes, and memory. A heavy OpenTelemetry SDK is excluded until measurement
shows it can meet the API budget. Private pprof is disabled by default and may be enabled only on a
private listener during controlled diagnostics.

Liveness checks only process health. Readiness checks PostgreSQL and expected Atlas revision, with
a short timeout. Ory, S3, OpenAI, and social providers do not make the read API unready.

## Deployment

The reverse proxy routes:

- `/admin` and `/graphql` to `cms-api`;
- `/auth` to Ory Kratos public API;
- media to the configured S3/CDN path.

Ory Admin API, pprof, database ports, and internal metrics stay on private networks. CMS and Ory
use separate databases and least-privilege roles. Atlas runs as a controlled release step before
new binaries receive traffic.

## Backup and restore

- Nightly PostgreSQL custom-format backups for CMS and Ory.
- Retention and off-host copies are configured outside application containers.
- S3 versioning is enabled where supported; inventory/checksum reports are retained.
- A scheduled restore drill creates isolated databases/buckets, restores both systems, checks
  schema revisions and row/object counts, and performs an authenticated read smoke test.
- A backup is not accepted as working until its restore has succeeded.

Runbooks must cover database restore, Ory restore, S3 reconciliation, stuck jobs, outcome-unknown
resolution, key rotation, rollback before write enablement, and failed cutover.

## Legacy extraction

`cms-migrate` reads the pinned legacy schema and storage using read-only credentials. It imports:

- users and credentials;
- authors and localized values;
- tags and localized values;
- media metadata and objects;
- micro-post current data and version history;
- one initial metadata snapshot per imported current global/localized row; legacy metadata has no
  historical revisions to reconstruct, so report history coverage from import onward;
- authors/tags/internal/external relations;
- SEO, publication timestamps, social state, and AI provenance/log metadata where safe.

Every legacy record receives a mapping row. Import phases checkpoint progress and use deterministic
upserts. Re-running a completed phase produces no duplicate identity, revision, object, relation,
or external effect.

## Credential migration

Payload uses PBKDF2-SHA256 with 25,000 iterations, a 512-byte derived key, a hex-encoded random salt,
and a hex-encoded hash. The importer converts it to Ory's accepted PBKDF2 PHC representation:

```text
$pbkdf2-sha256$i=25000,l=512$<base64 raw of ASCII hex salt>$<base64 raw of decoded hash>
```

A committed non-secret fixture proves that a known legacy password verifies through the selected
Ory version and is rehashed to the current configured algorithm on login. Production import stops
if the fixture or imported sample verification fails.

The conversion is based on Payload 3.82.1 using the ASCII hex salt string as PBKDF2 input, not the
decoded salt bytes. Legacy credential exports are treated as high-sensitivity temporary material,
encrypted in transit/at rest, excluded from logs, and destroyed after the verified cutover window.
Payload 3.82.1 uses a now-insufficient work factor, so Ory's successful-login rehash is required,
not optional compatibility behavior.

The private credential adapter creates an identity with a stable external import ID. It requires
HTTPS outside literal loopback, refuses redirects, and returns a conflict on duplicate creation.
Checkpoint reconciliation belongs to the importer. A lookup alone cannot establish which
credential was imported, and an ambiguous response never authorizes replacing a hash. The
native synthetic fixture verifies the exact stored PBKDF2 before login and the configured
bcrypt cost after login.

The first legacy user ordered by `(created_at, id)` is assigned `OWNER`; all others are `EDITOR`.
The dry-run and final report identify the selected owner and counts by role. Sessions are not
migrated.

## Migration verification

The report includes, per entity and locale:

- source, imported, skipped, and failed counts;
- mapping completeness;
- published/draft/revision counts;
- relation counts and orphan checks;
- canonical field hashes;
- object key, byte length, checksum when available, and successful S3 `HEAD`;
- missing translations and legacy anomalies;
- owner selection and credential-fixture outcome.

An anomaly must be resolved, explicitly accepted, or mapped to a documented quarantine record
before cutover approval.

## Production cutover

1. Complete rehearsals against current production-shaped snapshots.
2. Verify fresh backups and a completed restore drill.
3. Freeze legacy writes and show a visible maintenance state.
4. Run final incremental import and verification.
5. Deploy new CMS with writes disabled.
6. Smoke public reads, admin login, locale content, media, search, and job visibility.
7. Obtain explicit owner approval.
8. Enable new CMS writes. This is the irreversible boundary.
9. Monitor errors, jobs, database, S3, Ory, and memory.
10. Retain legacy read-only access for the approved observation window.

Before step 8, rollback restores routing to legacy and unfreezes it. After step 8, rollback requires
data reconciliation and a separately approved runbook; it is not presented as an instant switch.
