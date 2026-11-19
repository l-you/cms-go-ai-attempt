# Architecture decisions

These records explain the accepted specification baseline. Accepted means the owner chose the
direction; implementation and runtime verification are tracked separately in
[STATUS.md](../STATUS.md).

| ADR | Decision |
| --- | --- |
| [0001](0001-core-and-graphql.md) | Separate Go core and schema-first GraphQL |
| [0002](0002-postgres-and-revisions.md) | Strict PostgreSQL, localized rows, immutable post revisions |
| [0003](0003-identity-and-authorization.md) | Ory identity, CMS RBAC, private identity administration |
| [0004](0004-media-and-external-effects.md) | Direct S3 uploads and durable worker effects |
| [0005](0005-static-admin.md) | Static Next.js, shadcn, Lexical with canonical Markdown |
| [0006](0006-quality-and-resource-gates.md) | Strict quality checks, Woodpecker, measured RSS |
| [0007](0007-migration-and-cutover.md) | Read-only legacy extraction and one controlled cutover |
| [0008](0008-metadata-history-and-search-consistency.md) | Typed metadata history and search consistency |
| [0009](0009-retained-attempt-retry.md) | Retained failed attempts and durable bounded no-effect retry |
| [0010](0010-api-runtime-memory-headroom.md) | API-only runtime memory target with an unchanged kernel gate |
| [0011](0011-exact-long-url-uniqueness.md) | Exact long-URL uniqueness with bounded lock metadata |

| [0012](0012-api-memory-budget-20mib.md) | Owner-approved20MiB API ceiling; all final gates retained |

Keep the numbering stable. Supersede decisions with a new linked record rather than deleting or
rewriting the original rationale. New implementation details use the owning specification; add
an ADR only when the choice is significant or expensive to reverse.
