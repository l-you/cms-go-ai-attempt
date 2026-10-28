# CMS rewrite specifications

Status: **accepted by the owner on 2026-10-28**

Approval covers the specification baseline in commit `d22b1fe`. The owner replied "так" after
the specification summary and confirmed continuation with "ьак". Implementation planning is now
authorized. This approval does not authorize production deployment or container lifecycle actions.

The owner subsequently requested research and adaptation of metadata history and search consistency.
[ADR-0008](../adr/0008-metadata-history-and-search-consistency.md) records that authorized refinement.

These documents define the required behavior and boundaries of the RevoTale CMS rewrite.
They are implementation-neutral where possible and become the source of truth after approval.

## Approved capability map

The owner approved this delivery order:

1. foundation;
2. domain core;
3. persistence, identity, and media;
4. search and public delivery;
5. GraphQL and jobs;
6. static administration UI;
7. migration;
8. operations and production cutover.

Approval of the capability map does not approve these specifications automatically.

## Documents

- [requirements.md](requirements.md): externally observable behavior and acceptance criteria.
- [architecture.md](architecture.md): runtime topology, module boundaries, and dependency direction.
- [data-model.md](data-model.md): PostgreSQL types, entities, revisions, and invariants.
- [api-auth.md](api-auth.md): GraphQL contract rules, Ory integration, and CMS RBAC.
- [admin.md](admin.md): static Next.js administration application and editor behavior.
- [jobs-media-ai.md](jobs-media-ai.md): durable jobs, S3 uploads, AI translation, and AI images.
- [operations-migration.md](operations-migration.md): CI, deployment, observability, migration, and cutover.
- [../../CONSTRAINTS.md](../../CONSTRAINTS.md): enforceable quality and resource budgets.

## Authority order

When sources disagree, use this order:

1. explicit owner decisions recorded in these specifications;
2. verified Git history of `cms/`;
3. current code at the pinned `cms/` submodule revision;
4. current official dependency documentation;
5. inferred behavior, clearly marked as an assumption.

The `cms/` submodule is read-only. Framework-specific Payload behavior is evidence, not an
architecture to reproduce.

## Scope

The rewrite includes content, localization, revisions, hooks, media, search, jobs,
AI translation, AI image generation, authors, tags, relations, SEO, authentication,
authorization, import, deployment, backup, restore, and one production cutover.

## Non-goals

- Payload GraphQL compatibility.
- A general-purpose plugin or runtime hook framework.
- Multi-tenancy.
- Server-side Next.js runtime behavior.
- Moving the public website or tools back into this repository.
- Migrating active Payload sessions.
- Automatically pushing commits or deploying production.

## Fixed decisions

- PostgreSQL is the system of record.
- Markdown is canonical content; Lexical is an editor adapter.
- Locale is an explicit column and foreign key, not a JSON object key.
- Every accepted post or editable metadata change creates an immutable revision. Draft/publish
  applies to posts; other metadata becomes current immediately with restorable history.
- Ory Kratos owns identity and sessions; CMS owns roles and authorization.
- The first imported user by `(created_at, id)` is `OWNER`; all others are `EDITOR`.
- The Ory Admin API is reachable only from private service networks and migration tooling.
- Atlas Community Edition migrations are forward-only.
- The API and worker are separate processes so AI and image memory cannot hide API RSS.
- The production API process must stay at or below 16 MiB peak RSS under the defined smoke load.
- The only CI system is Woodpecker.

## Accepted compatibility changes

These differ deliberately from legacy implementation details while preserving product behavior:

- Slugs are unique per locale instead of globally shared by all translations.
- Hidden write hooks become explicit application commands or derived values.
- Author defaults are returned by a query and submitted explicitly by the admin mutation.
- AI provenance is a typed revision origin instead of a localized boolean.
- Full AI prompts and responses are not retained indefinitely by default.
- Media uploads use direct signed S3 transfer; the API never buffers the object body.
- Published and draft pointers are per locale.

## Approval gate

The specification gate is complete. The implementation plan must be reviewed before atomic task
breakdown and implementation. Material changes to these accepted contracts require a recorded
owner decision and an ADR that explains what changed and why.
