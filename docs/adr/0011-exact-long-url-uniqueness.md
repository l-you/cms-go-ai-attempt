# ADR-0011: Exact uniqueness for long external-link targets

Status: Implementation decision within approved CMS-META-003 and autonomous task gates.
Production schema application, write enablement and deployment remain separate.

## What

Keep complete canonical targets in the https_target domain with C collation. Use a
nonunique native HASH index for equality lookup. A BEFORE trigger serializes URL changes
through a fixed 256-row smallint lock registry, then compares the full target text.

The first SHA-256 byte selects only the lock bucket. It never becomes a unique identity
or replaces the stored URI. Different URLs in the same bucket remain valid. Native hash
index collisions also require full-text equality; the index itself does not enforce uniqueness.
[PostgreSQL hash indexes](https://www.postgresql.org/docs/18/hash-index.html) document
their compact, lossy equality lookup and absence of unique-index enforcement.

Every insert locks its new bucket. A changed target locks both old and new buckets in
ascending order. Each lock performs a real no-op tuple UPDATE and lasts until transaction
end. The registry permits only those no-op updates; inserts, deletes, key changes and
truncation are refused after its initial seed.

The trigger is VOLATILE. Under Read Committed, its equality query receives a fresh
snapshot after waiting. Under Repeatable Read/Serializable, a bucket tuple changed
since the caller's snapshot forces a serialization failure and a complete retry.
[Volatile snapshots](https://www.postgresql.org/docs/18/xfunc-volatility.html) and
[transaction isolation](https://www.postgresql.org/docs/18/transaction-iso.html)
supply the database mechanisms. This combined locking protocol is our CMS design.

## Why

A direct unique B-tree on a large text target introduces an index-entry size failure.
A unique digest would make a hash collision a false uniqueness conflict. An arbitrary
URL length cap or truncation would change the accepted target model. A hash index alone
cannot enforce uniqueness, and an advisory lock alone cannot refresh a fixed snapshot.

The fixed registry bounds lock metadata independently of URL count. Shared URL heads
and immutable snapshots are introduced together: current versions point to exact typed
snapshots, snapshots cannot mutate, and restore sources must own the same entity, exact
fields and an earlier version. Retired rows retain their unique current URL. Editing a
target releases its old current URL, while historical snapshots retain that old text.
A later restore must recheck current uniqueness.

## Verification and limits

Real PostgreSQL tests observe blocked backend PIDs before releasing the holder. They
cover duplicate and distinct same-bucket inserts at all three isolation levels, competing
updates, fresh retries, same-statement duplicates, 20 simultaneous inserts with exactly
one committed head/snapshot/change, long targets and retained retirement uniqueness.
They also verify lock-registry protection, released old-key waits and exact restore
provenance, including foreign identical historical fields, future source refusal and
selected retirement state. [Actual results and remaining issues](../reports/p04-external-link-shared-verification.md)
include the retained native recovery failure and passing repeats. There is no mock
database or synthetic-clock proof.

Unrelated same-bucket writes may wait or require a fixed-snapshot retry. That is a bounded
contention tradeoff, not a data collision. Multi-entity transactions still need normal
deadlock/serialization handling; per-row key order does not promise deadlock-free arbitrary
batches. The API transaction slice will bind this schema to restricted grants and typed
command outcomes. No new public API or API-memory acceptance is implied by this schema.

## Compatibility and rollback

Atlas 20261107000300 is additive and preserves prior metadata. API and worker builds
require its exact SchemaVersion. Earlier binaries fail readiness after schema advancement.
Use a matching forward-fixed build rather than editing Atlas rows to force health.
No production apply or new API grants is authorized by this record. Once content exists,
dropping current/history or lock tables is destructive and requires the separate migration
and production approval boundary.
