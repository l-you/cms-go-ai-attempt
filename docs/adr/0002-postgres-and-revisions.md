# ADR-0002: Strict PostgreSQL and independent localization histories

Status: Accepted with the specification baseline `d22b1fe` on 2026-10-28.

Refinement: [ADR-0008](0008-metadata-history-and-search-consistency.md) adds typed metadata
snapshots and explicit search consistency rules; it supersedes the mutable-only interpretation of
non-post history below.

## Context

Legacy posts combine global relations/attachment and localized content/SEO. Per-locale publishing
needs separate history without turning shared fields into implicit localized data.

## Decision

Use PostgreSQL 18, pgx, sqlc-authored queries, and Atlas Community/self-hosted migrations. Closed
internal sets use stable numeric values with named Go/GraphQL enums and database checks. Locale
codes use explicit foreign keys. IDs are UUIDv7; ordering uses timestamps/sequences and ID ties.

Localized values use `(entity_id, locale)` rows. Post changes group immutable global and localized
revision snapshots; published/draft pointers are explicit. Per-locale slugs reserve draft and
published routes and preserve old public slugs as redirects. Restore creates a new revision.
Non-post localized metadata uses optimistic row versions and recorded provenance.

Atlas migrations are forward-only, checksummed, and replayed from empty and released fixtures.
Database constraints protect nullability, ownership, enum ranges, references, and uniqueness.

## Alternatives

- Locale JSON or dynamic columns: weakens the requested explicit schema and field-level queries.
- A complete post copy per locale: duplicates shared relations and makes global edits ambiguous.
- Mutable revision rows: breaks reliable restoration and AI source provenance.
- Runtime auto-migration: makes startup an uncontrolled release operation.

## Consequences

Global publish affects every locale that uses the global snapshot; UI and tests must show this
scope. Import reconstructs global and localized revision history with stable mapping records.
Retained revision references prevent deleting media needed by restore.

## Contracts

[Data model](../specs/data-model.md), [requirements](../specs/requirements.md), and
[migration](../specs/operations-migration.md) specify the exact behavior.
