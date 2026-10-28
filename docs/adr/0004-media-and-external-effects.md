# ADR-0004: Direct uploads and durable worker effects

Status: Accepted with the specification baseline `d22b1fe` on 2026-10-28.

## Context

Image decoding and AI responses have memory and latency costs incompatible with the API RSS
target. Database transactions cannot make external paid calls exactly once.

## Decision

Separate API and worker processes. Browser uploads go directly to S3 through expiring signed URLs
with a 20 MiB cap. API finalization checks metadata and queues worker verification. Only validated
media becomes visible. Independent media records can share a content-addressed verified blob.

Use PostgreSQL jobs with bounded leases, `FOR UPDATE SKIP LOCKED`, compare-and-set completion,
semantic deduplication, and per-attempt dispatch records. No provider call holds a DB transaction.
Paid generation disables SDK retries. Ambiguous dispatch becomes `OUTCOME_UNKNOWN` and requires
owner resolution; local idempotent work can be reclaimed.

AI post translation/image/SEO work references immutable revisions and applies conditionally.
Other localized entities use expected row versions. Full AI bodies have a 30-day retention policy;
metadata is redacted and durable. Provider image URLs are not fetched.

## Alternatives

- Proxy upload bytes through GraphQL: puts object-size allocations in the API budget.
- Inline AI calls: turns provider latency/failure into an editorial request failure.
- In-memory queue: loses accepted work after a crash.
- Retry every timeout: can create duplicate paid generations or social posts.
- One unique media row per digest: prevents independent captions for identical bytes.

## Consequences

Admin must expose asynchronous verification and job outcomes. Blob verification/copy must use a
stable object version or conditional operation so a presigned-URL replay cannot change verified
bytes. Orphan objects and expired uploads need reconciliation. Worker RSS is measured separately.

## Contracts

[Jobs/media/AI](../specs/jobs-media-ai.md) and [data model](../specs/data-model.md).
