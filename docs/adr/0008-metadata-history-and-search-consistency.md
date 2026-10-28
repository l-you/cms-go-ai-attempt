# ADR-0008: Metadata history and transactional search consistency

Status: Accepted for documentation adaptation requested by the owner on 2026-10-28.

This record refines [ADR-0002](0002-postgres-and-revisions.md). It supersedes the interpretation
that non-post row versions/provenance alone satisfy the immutable-history requirement. The
implementation plan remains a draft; no task/implementation gate is opened by this record.

## Context

The owner requested integer `post_kind` and research-backed adaptation of metadata revision and
search contracts. The prior draft asked AI for a derived field, mixed immutable-history promises
with mutable-only metadata, and omitted the all-locale update required by shared publication.

## Evidence

- [Payload versions](https://payloadcms.com/docs/versions/overview) explicitly separates history
  with immediate visibility from versions with drafts. Revision history does not require drafts.
- [Directus versioning](https://directus.com/docs/guides/content/content-versioning) distinguishes
  a content version from revisions that record changes and support reverting.
- [PostgreSQL search](https://www.postgresql.org/docs/18/textsearch-tables.html) documents a stored
  generated vector with GIN and explicit search configuration.
- [Generated columns](https://www.postgresql.org/docs/18/ddl-generated-columns.html) restrict
  expressions to immutable functions and the current row; they cannot maintain cross-table joins.
- [Row locking](https://www.postgresql.org/docs/18/explicit-locking.html) and
  [isolation](https://www.postgresql.org/docs/18/transaction-iso.html) provide the concurrency
  mechanisms, but application commands must choose a consistent locking/snapshot protocol.

These sources establish capabilities and constraints. The following combined design is our
engineering choice for this CMS, not a claim of one universal CMS recommendation.

## Decision

1. Keep numeric `post_kind`: PostgreSQL `smallint`, named Go `PostKind int16`, stable `1 SHORT`/
   `2 LONG`, and a GraphQL enum. Derive it from target-language content in Go and verify with a
   database check. AI and edit inputs cannot assign it.
2. Preserve immutable history for editorial metadata using typed snapshots plus current rows.
   Saving is immediately visible; only posts need independent draft/publication state. Restore
   creates a new validated revision under optimistic concurrency. Audit stores redacted actions,
   while typed content snapshots support restoration. No JSON event replay framework is needed.
3. Build search rows in application transactions. A global post publish updates every currently
   published locale, at most eight. PostgreSQL derives each vector from the projection's own text.
   Author/tag results index their own metadata; post results do not duplicate that text.
4. Normal writes and rebuild lock the same owning row and read canonical state after locking.
   Rebuild operates in bounded entity transactions, never replacing live data from stale snapshots.
   Each returned result resolves its projection and content using one consistent SQL snapshot.

## Alternatives and consequences

- Row version plus a redacted audit alone is simpler, but cannot restore overwritten author/media
  text after an accidental human or AI edit. It also fails the existing immutable-history promise.
- Drafts for every metadata row would introduce publication coordination absent from legacy needs.
- Generic JSON revisions lose the strict column/FK guarantees the owner requested. Typed snapshots
  add tables and storage, but history is read on demand and does not need an in-process cache.
- Asynchronous search projection permits a published response to disagree with search. The bounded
  locale count makes synchronous update practical; related-name duplication is avoided to keep
  rename work bounded.
- A generated vector cannot update domain joins. Explicit projection updates and per-entity
  locking are still required. Read committed alone does not give one snapshot across several
  loader statements; use a single query or bounded read-only repeatable-read operation.

Legacy metadata import creates initial snapshots only. Retained metadata avatar references protect
their files; restoring media text cannot recover an already deleted binary. Numeric mappings,
history/restore conflicts, global publish fan-out, rollback, and rebuild races require real SQL
tests before implementation is accepted.
