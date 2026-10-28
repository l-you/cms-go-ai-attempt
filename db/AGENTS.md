# PostgreSQL and migration boundary

Atlas Community versioned SQL owns schema evolution; sqlc queries own application reads/writes.
Run all commands through the existing cms-go Dev Container. Never use Atlas docker:// URLs,
Atlas Cloud login or automatic migration-on-API-start. Local `atlas_dev` is disposable only.

Every table has a primary key, explicit nullability and ownership comments. Every foreign key
names delete/update actions. Closed values and locale references require database constraints.
Test real PostgreSQL constraints/transactions; generated Go code is never hand-edited.

Use `task migration:replay`, `task migration:apply`, `task generate:sql` and `task generate:check`
once those tasks exist. Production database access, migrations and write enablement require
separate owner authorization, even when local commands pass.
