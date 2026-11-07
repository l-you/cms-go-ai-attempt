# Architecture

This document defines the dependency direction and runtime topology. Maintainers need it to
place code without coupling the domain to transport, storage, identity, or UI frameworks.

## Runtime topology

```text
browser
  ├─ /admin/*   -> cms-api embedded static files
  ├─ /graphql   -> cms-api
  ├─ /media/*   -> S3/CDN or signed object URL
  └─ /auth/*    -> Ory Kratos public API

cms-api    -> PostgreSQL, Ory public session endpoint, S3 signing
cms-worker -> PostgreSQL, S3, OpenAI, social providers, Ory Admin on private network
cms-migrate/import -> new PostgreSQL, legacy PostgreSQL (read-only), legacy/new S3,
                      Ory Admin API on a private network
Ory Kratos -> separate PostgreSQL database
```

The API and worker are separate processes. A release image may contain all binaries, but each
process has a distinct command, configuration surface, health signal, and resource report.

## Repository boundaries

The intended structure is:

```text
cmd/
  cms-api/
  cms-worker/
  cms-migrate/
internal/
  core/
    content/
    identity/
    media/
    jobs/
  application/
  adapters/
    postgres/
    idnahost/
    ory/
    s3/
    openai/
    social/
  transport/graphql/
admin/
  src/
db/
  migrations/
  queries/
docs/
cms/                 # read-only git submodule
```

Nested `AGENTS.md` files are required when the `admin/`, Go service, and migration boundaries
exist. They narrow stack rules without duplicating repository-wide policy.

## Dependency rule

Dependencies point inward:

```text
transport ─┐
adapters  ─┼─> application -> core
commands  ─┘
```

`internal/core` may import only the Go standard library and other packages inside `core`.
It must not import gqlgen, pgx, sqlc output, Ory clients, S3 clients, OpenAI clients, Next.js,
or environment/configuration packages.

`internal/application` owns use cases, transaction boundaries, authorization checks, ports,
idempotency, and orchestration. It speaks in domain types, never generated GraphQL or SQL types.

The external-link host mapper is a typed function port. The idnahost adapter contains
the IDNA SDK and its lookup profile; neither core nor application imports the SDK.
Depguard permits that dependency only inside the dedicated adapter.

Adapters implement narrow application ports. Transport code maps GraphQL input/output to
application commands and results. Generated code is replaceable and contains no policy.

## Core contracts

The core owns:

- IDs and validated value objects;
- locale and role closed sets;
- revision construction and validation;
- post-kind derivation;
- slug normalization;
- Markdown reference extraction;
- publish/unpublish state transitions;
- authorization capabilities as input to application policy, not Ory wire types;
- job state transitions independent of PostgreSQL claiming details.

The core does not own:

- database transactions;
- HTTP cookies or Ory session JSON;
- GraphQL pagination encoding;
- S3 presigned URLs;
- provider retry timing;
- Next.js routing or UI state.

## Application transactions

One use case owns one explicit database transaction. The transaction contains canonical writes,
relation updates, revision pointers, audit rows, search projection updates, idempotency claims,
and outbox/job rows required by that command.

No network call occurs inside a database transaction. External effects are represented by a
durable job or outbox event first. A worker stores provider results before applying conditional
domain changes.

Post global publication updates every published locale's search row under the same post lock and
transaction. Metadata writes append typed history and update their own projection atomically.
The PostgreSQL projection vector is generated from its same-row text; domain joins and publication
policy remain explicit application work. Rebuild uses the same entity lock and projection builder
as normal writes so an old rebuild snapshot cannot overwrite a newer publication.

## Hooks replacement

There is no generic runtime hook or plugin framework. Legacy hooks map to explicit ownership:

| Legacy behavior | New owner | Why |
| --- | --- | --- |
| slug formatting | pure core policy | deterministic and testable |
| post kind | derived revision value | cannot drift from content |
| default authors | `postCreationDefaults` query | convenience is visible, mutation remains explicit |
| reset `autoTranslated` | typed revision origin | provenance is immutable |
| queued locales | unique durable jobs | job state is authoritative |
| author slug copy | normalized relation/query | no denormalized drift |
| SEO image fallback | presentation mapper | no duplicated storage |
| Markdown link replacement | revision command | canonical content and relations commit together |
| published timestamp | publish transition | assigned once under a lock |

## Configuration

Configuration is parsed once at composition roots into strict structs. Invalid, unknown, or
missing production values fail startup. Secrets are read from mounted files or environment
references and never printed.

Provider model names remain strings because they are external identifiers. Internal states,
roles, job kinds, revision origins, and providers are closed numeric types.

## Static administration delivery

`next build` produces a static export. The Go build embeds or copies the export into the final
image. The API serves static assets with immutable caching for hashed assets and no-cache for
HTML entry points. Unknown `/admin/*` routes return the appropriate exported page, not the public
GraphQL error handler.

There is no Node.js runtime in the production image.

## Deployment units

Minimum production units are:

- one or more `cms-api` replicas;
- one or more `cms-worker` replicas, initially one;
- PostgreSQL 18 for CMS;
- Ory Kratos and its separate PostgreSQL database;
- S3-compatible object storage;
- reverse proxy/TLS termination.

Workers may be stopped without making content reads unavailable. Writes that require async work
remain queued and visible. API readiness does not depend on OpenAI or social providers.

The API has no route or client for Ory Admin. Owner identity operations enqueue durable jobs for a
worker on the private network; migration tooling is the only other Ory Admin client.

## Failure boundaries

- PostgreSQL unavailable: API not ready; no write is acknowledged.
- Ory public API unavailable: public reads continue; authenticated operations fail closed.
- S3 unavailable: content without object access remains queryable; upload/finalize fails safely.
- Worker unavailable: jobs remain queued; API stays ready.
- AI/social provider unavailable: bounded retries or explicit terminal/unknown state; no content
  pointer moves unless a complete validated result exists.
- Static assets missing: build fails; API must not start with a partially embedded admin bundle.
