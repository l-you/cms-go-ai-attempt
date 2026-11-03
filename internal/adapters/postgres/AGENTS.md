# PostgreSQL adapter

Only this boundary imports pgx and sqlc-generated `sqlgen` types. Map generated rows to explicit
core/application types before returning them. Queries are authored in db/queries and regenerated.
Do not place authorization, publication or transaction orchestration policy here.

Integration tests use an explicit disposable `CMS_TEST_DATABASE_URL`; absent access is a failure,
never a skipped test. Runtime credentials and underlying connection strings are not log output.
Close connections with a fresh bounded cleanup context because testing contexts are canceled
before cleanup callbacks run.


Committed idempotency/audit fixtures use newAcceptanceDatabaseFixture: a newly created local CMS
database migrated by actual Atlas and dropped only by its owner fixture. Never disable history
triggers or delete immutable accepted records for cleanup. Migration-owner schema proof does not
prove API runtime grants or application transaction/replay acceptance; verify those separately.

API role fixtures create the ephemeral login before its owned migrated database. Cleanup closes
owned connections, drops that database (removing grants), then drops only the login. Apply the
exact template inside an explicitly owned transaction. These API fixtures must not use DROP OWNED
on a shared CMS DB or expand privileges to avoid exercising invoker-security deferred checks.
