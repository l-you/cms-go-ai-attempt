# Local database verification

Run inside the existing cms-go Dev Container. These commands use the configured disposable `cms`
and `atlas_dev` databases. They do not start PostgreSQL, Docker or production migrations.

1. `task atlas:install` downloads the exact Atlas Community 1.3.0 binary into ignored `bin/` and
   verifies the checked-in official Linux arm64/amd64 SHA-256. No global tool is replaced.
2. `task migration:replay` checks integrity and replays migrations against disposable `atlas_dev`.
3. `task migration:apply` applies pending files to the explicit local `DATABASE_URL`.
4. `task generate:sql` regenerates pgx query types using pinned sqlc 1.31.1.
5. `task generate:check` compares real generated output and validates Atlas checksums.
6. `task test:integration` runs real PostgreSQL queries/constraints. Missing test access fails.

Never point local tooling variables at production. Migration apply is an explicit operator action;
the API does not migrate on startup. Applied migration files are immutable. Add a new file and
regenerate the Atlas checksum for each future change. Do not re-hash away an unexpected mismatch.

The installed standard Atlas binary rejected migration lint behind Pro. The repository-local
Community binary was verified to perform lint/replay without login or Cloud. The Dev Container
Dockerfile now selects `--community` for the next owner-controlled rebuild; no rebuild was run.
Atlas CE does not inspect every function/trigger object as a declarative schema feature. Real
PostgreSQL integration tests verify the locale triggers and their deferred commit behavior.

Locale evidence: pinned legacy `cms/src/i18n-config.ts` defines eight regional CMS codes with
`en-US` as default. `cms/src/src/i18n/config.ts` has short public website path codes; those are a
different boundary. Relevant author history includes `36cb7b8`, `38e4602`, and `d040e2e`. The new
registry preserves CMS codes, order and default. Native display names and explicit PostgreSQL
dictionaries are new storage metadata defined by the approved data model.

Constraint fixtures mutate shared seeded rows in rolled-back transactions. A transaction advisory
lock isolates these destructive fixtures; it is not evidence of concurrent application behavior.
One race run exposed SQLSTATE `40P01`; reduced and full ten-run attempts did not reproduce it before
the fix. After isolating the shared fixtures, ten full real-database race runs passed. All SQLSTATE
assertions remain intact. The FK fixture uses rollback-scoped regular DDL because PostgreSQL
forbids temporary tables from referencing permanent tables.

The API pool explicitly enforces the configured maximum, zero minimum/idle minimum, 32-entry
statement/description caches, 3-second connect timeout and 1-second ping timeout. URL pool hints
cannot increase these limits. Startup errors format without the DSN or underlying diagnostic.
The API pool accepts pgx modes that ask PostgreSQL to describe parameters: `cache_statement`
(default), `cache_describe` and `describe_exec`. It rejects `exec` and `simple_protocol`
at startup because the API binary omits pgx's default parameter type registrations.
The restriction applies to the API pool.

Readiness uses generated SQL against Atlas-owned revision metadata. `db/external/atlas.sql` is a
sqlc-only projection of the fields used, never an application migration or a replacement table.
Expected version must match the latest migration filename; all revisions must be fully applied and
have no nonempty error. Atlas 1.3.0 stores successful error as an empty string, and NULL is also
accepted. Real tests terminate only their own newly created session to prove loss fails closed;
all revision-corruption fixtures roll back without changing committed Atlas history. Pair the
database migration with a binary compiled for its exact Atlas version because the earlier
binary refuses the new version. For migration 20261106000200, the PostgreSQL integration suite
also creates an owned empty database, applies all Atlas files, and commits a synthetic metadata
import change and restore. Rejection cases use rolled-back transactions.

## Author avatar upgrade

Atlas revision 20261106000700 replaces the two avatar foreign keys with availability-aware
composite keys. A populated disposable database verifies backfill of an existing live avatar
and its retained revision. Before applying to a populated installation, inspect existing
references that target deleted media:

~~~sql
SELECT 'author' AS scope, a.id, a.avatar_id
FROM public.authors AS a JOIN public.media AS m ON m.id = a.avatar_id
WHERE m.deleted_at IS NOT NULL
UNION ALL
SELECT 'author_revision', r.id, r.avatar_id
FROM public.author_revisions AS r JOIN public.media AS m ON m.id = r.avatar_id
WHERE m.deleted_at IS NOT NULL;
~~~

Any returned row requires operator resolution before the migration. The migration preserves
the references and fails if existing history points to unavailable media.

## Woodpecker connection

The declarative postgres workflow depends on quality and targets only its fixed private `postgres`
service with separate `cms` and `atlas_dev` databases. Configure the CI-only secret
`cms_ci_postgres_password`; it authenticates this disposable service through `PGPASSWORD`.
No database URL can be supplied by a secret in the CI Atlas environment. Never reuse production
credentials. Both workflow configurations pass strict local CLI lint, but remote execution and
repository merge protection remain unverified because no push/CI connection action was authorized.

What: reproducible SQL generation, Community migration checks, and real local DB evidence.
Why: database constraints and generator drift require actual tools and PostgreSQL, not fake ports.

## Author translation acceptance upgrade

Atlas revision 20261106000800 introduces operation 5 on the existing immutable command ledger.
A populated disposable upgrade proves existing creation receipts remain readable before the
new edit operation is accepted. Atlas warns about the new unique audit index. Its predicate
is operation 5, which the preceding schema rejects, so valid pre-upgrade rows cannot collide.
