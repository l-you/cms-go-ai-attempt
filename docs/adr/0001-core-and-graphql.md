# ADR-0001: Separate Go core and schema-first GraphQL

Status: Accepted with the specification baseline `d22b1fe` on 2026-10-28.

## Context

The owner wants a small, understandable CMS whose business rules survive transport or storage
changes. Payload's generated API and hidden hooks are not the desired new interface.

## Decision

Use `internal/core` with standard-library-only dependencies. Application use cases own commands,
authorization, transactions, idempotency, and ports. PostgreSQL, Ory, S3, and AI live in adapters.
Handwritten gqlgen schemas define explicit public/admin operations and typed result unions.
Generated SQL and GraphQL types stay outside the core.

Every local mutation commits its domain state, relations, audit, projections, and durable effects
atomically. Network effects run outside database transactions. Commands validate expected global
and translation revision IDs for every pointer they can move.

## Alternatives

- Reproduce Payload generic CRUD and hooks: hides the command order the owner wants to understand.
- PocketBase: does not meet the owner's selected PostgreSQL and gqlgen architecture.
- REST-only API: simpler transport, but does not implement the explicit GraphQL requirement.
- Generic plugin system: adds indirection without a required product capability.

## Consequences

Mapping code is explicit and tested. Small use-case ports avoid an ORM or universal repository.
Transport tests cover budgets, authorization, errors, and bounded query counts. Import/dependency
checks enforce the boundary mechanically.

## Contracts

[Architecture](../specs/architecture.md), [GraphQL/auth](../specs/api-auth.md), and
[constraints](../../CONSTRAINTS.md) remain the detailed contracts.
