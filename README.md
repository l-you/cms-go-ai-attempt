# RevoTale CMS Go

> [!WARNING]
> **Archival notice**
>
> This repository is being archived. I decided to take a simpler approach:
> use a regular Excel spreadsheet with my own simple architecture instead of
> rewriting the CMS one for one.
>
> This project was fully AI-generated, with an attempt to build almost
> everything through a single prompt.

A strict Go CMS with a static Next.js administration application. The rewrite is in its foundation
stage; a read-only locale/health API probe runs, while the production admin and importer are pending.

## Development

Open this repository in its VS Code Dev Container. The user controls container startup/rebuild.
Run commands from `/workspaces/cms-go` inside the already-running container.

The container provides Go 1.27.4, Node, pnpm, Task, Atlas, and PostgreSQL databases `cms` and
`atlas_dev`. Exact versions are recorded in `.devcontainer/` and `docs/STATUS.md`.

## Available checks

| Command | Current behavior |
| --- | --- |
| `task test` | Run Go and TS tests; optional Go flags follow `--` |
| `task test:race` | Run tests with the race detector |
| `task test:coverage` | Report-only coverage; blocking core/native gates are separate |
| `task test:coverage:core` | Fresh core collection and exact90% gate |
| `task test:coverage:native COVERAGE_RUN=<fresh-project-coverage-path>` | Real native/process coverage and exact90/80/completeness gates |
| `task security:dependencies` | Complete lockfile inventory; high/critical or unresolved OSV findings fail |
| `task security:dependencies:tool` | Real OSV fixtures plus severity/inventory regressions and strict lint |
| `task security:secrets` | Fully redacted reachable-history and staged-content scan |
| `task security:secrets:source SCAN_DIR=<fresh-project-coverage-path>` | Scan current Git-candidate source through a bounded snapshot |
| `task security:go` | Blocking runtime/native source scan; current result is recorded in docs/STATUS.md |
| `task security:go:tool` | Real affected/fixed scanner fixture regressions |
| `task lint:go` | Pinned golangci-lint 2.15.0 with `default: all` |
| `task format:check` | Check Go formatting without changing files |
| `task check:architecture` | Check real core dependency graph and forbidden-import fixtures |
| `task check:source` | Enforce Go 120-column/80-function/400-file limits |
| `task lint:admin` | All stable Biome rules plus physical TS/source-language checks |
| `task typecheck:admin` | Strictly typecheck current admin and quality TS files |
| `task test:admin` | Run current Vitest tests |
| `task validate:foundation` | Verify only the currently implemented foundation |
| `task ci:check` | Strict Woodpecker lint without executing containers |
| `task atlas:install` | Checksum-verified, repository-local Atlas Community binary |
| `task migration:replay` | Integrity and real empty replay/lint on disposable atlas_dev |
| `task migration:apply` | Explicit pending migration apply on local cms database |
| `task generate:sql` | Generate real sqlc query types from SQL |
| `task build:api` | Build the current read-only API probe with production linking flags |
| `task generate:graphql` | Regenerate schema-derived gqlgen executable/model output |
| `task generate:check` | Detect SQL/GraphQL output and Atlas checksum drift |
| `task test:integration` | Execute real PostgreSQL locale/constraint/cancellation tests |
| `task fix` | Format Go source |

Go tooling has a separate pinned module at `tools/go.mod` and runs through `go tool -modfile`.
Tool dependencies do not become API dependencies. Testify is a test-only dependency.

`.woodpecker/quality.yml` checks the current foundation on push, pull request and manual events.
Official images and the native clone plugin are pinned by digest; recursive submodules are disabled.
The CLI validator is independently locked in `tools/ci/`. Remote CI execution is not yet verified.

The complete `task validate`, Ory/S3 integrations, load tests,
production admin build, and browser checks are specified but not yet implemented. Do not treat current
checks as proof of production readiness.

See [database development](docs/runbooks/database-development.md) for exact migration and CI scope.

GraphQL currently exposes a tested public locale read through real PostgreSQL. It is an internal
handler and runnable probe. Request budgets, lifecycle and redacted error handling pass
locally; see [request boundary](docs/runbooks/graphql-requests.md). gqlgen output is isolated from
handwritten resolvers and core/application types. `generate:check` regenerates GraphQL and compares
with the Git index; fresh intended generated changes must be staged as their baseline. CI compares
against the clean checkout. SQL drift uses sqlc's non-mutating diff command.

See [API process](docs/runbooks/api-process.md) for configuration/lifecycle and early measured RAM
experiments. Short subset results do not prove the complete-duration or final CMS workload gate.

## Architecture and continuation

Read [AGENTS.md](AGENTS.md), [constraints](CONSTRAINTS.md), [status](docs/STATUS.md), and the
[task ledger](docs/tasks/README.md) before changing code. [Specifications](docs/specs/README.md)
and [ADRs](docs/adr/README.md) own the accepted design. `cms/` is pinned read-only legacy evidence.

An existing container created before the Go1.27.4 upgrade may still set
`GOTOOLCHAIN=local` with Go1.27.3 installed. Inside that existing container,
run project commands with `GOTOOLCHAIN=go1.27.4`, for example:

```sh
GOTOOLCHAIN=go1.27.4 task test
```

The official Go toolchain downloads to container-managed storage. This does
not require replacing/rebuilding the container or changing host tools.
