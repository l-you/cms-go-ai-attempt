# go-cms-rewrite

Concrete CMS application built on top of `humming-cms`.

## Scope (v1)
- Admin-only runtime + static admin assets.
- GraphQL API endpoint.
- Domain modules: users, authors, tags, media, micro_posts, search, translation, image_generation, jobs.
- Bun static SQL repositories by default.

## Relationship to humming-cms
- `humming-cms` provides runtime contracts and generation workflows.
- `go-cms-rewrite` provides app-specific policies, schemas, and domain behavior.
