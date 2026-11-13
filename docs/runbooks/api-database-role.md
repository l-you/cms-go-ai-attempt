# API command-acceptance database role

**What:** [api.sql](../../db/roles/api.sql) prepares exact permanent-object grants for a fresh API
login; [api_role.sql](../../db/queries/api_role.sql) and APIReadiness verify effective authority
read-only. **Why:** local acceptance needs actor locking, targeted mapping updates and complete
job/receipt/audit writes while keeping worker transitions and retained history isolated.

## Capability boundary

| Object | Granted capability |
| --- | --- |
| locales | SELECT code/enabled/default/display/order/search configuration |
| cms_users | SELECT id/external id/email/role/active; UPDATE active/role/updated_at only |
| jobs | SELECT complete envelope; INSERT id/kind/semantic key/payload/creator |
| idempotency_keys | SELECT; INSERT actor/operation/command/hash; UPDATE state, typed results, unchanged author/tag receipt flags, tag results and completion |
| audit_events | SELECT; INSERT typed event columns including author and tag targets, excluding creation-time override |
| authors | SELECT identity, profile, revision state and timestamps needed by queries; INSERT initial head; UPDATE shared profile fields, revision pointers and timestamps |
| author_translations | SELECT and INSERT profile text and revision head; UPDATE name/bio/origin/version/current revision |
| author revisions and metadata changes | SELECT columns needed by acceptance checks, including metadata command scope; INSERT immutable snapshots and change |
| tags and tag revisions | SELECT fields needed by acceptance, search and history; INSERT heads and immutable snapshots including retirement; UPDATE shared identifier/head/timestamps |
| tag_translations and revisions | SELECT exact-locale title and revision fields; INSERT localized heads and snapshots; UPDATE title/origin/version/current revision |
| search_documents | SELECT projection inputs; INSERT and UPDATE derived author/tag fields; table-level DELETE for projection removal |
| job_attempts | SELECT job_id/attempt_number/finished_at/outcome only |
| Atlas history | SELECT version/applied/total/error |
| Schemas | USAGE public and atlas_schema_revisions |

The API can lock user rows because it has column-level UPDATE. The test revokes all three
mapping UPDATE grants and observes SQLSTATE 42501 on actor locking. See
[SELECT](https://www.postgresql.org/docs/18/sql-select.html). The API adapter acquires the
transaction-scoped advisory lock (763002, 3) before actor and target row locks at READ COMMITTED.
It checks active owners and writes the local effect and acceptance records with this lock held.
Author creation locks the actor row, reads the scoped receipt, and on a new command inserts
the heads, snapshots, projection and audit before completing the receipt. Public author lookup
adds read access to the author deletion marker so the SQL selector can exclude retired authors.
Translation edits lock the author root with `FOR NO KEY UPDATE`. PostgreSQL requires UPDATE
on at least one column for that lock. The grant covers `authors.id`, whose changes are blocked
by the retained revision foreign key. The adapter locks the actor first and reads the exact
translation head after acquiring the author lock. The role can refresh and remove derived
search documents. It cannot delete canonical author or revision rows or access media tables.

The API login is a trusted service credential. Standalone SQL issued as that login can change
local authority without recording a command and can bypass the last-owner rule. The application
adapter applies the rule before accepting an authority change.

Deferred invoker-security checks read full linked job/key/audit records. Queue-head validation
counts attempts; retained-attempt validation also reads finished_at/outcome. Real commit first
failed42501 without these reads. Only those four attempt columns are granted: lease owner/expiry,
dispatch, provider request ID, retries and attempt writes remain inaccessible. Existing applied
migrations and invoker-security functions stay unchanged.

No private apply-result/failure/retry function EXECUTE is granted. There is no job state/payload
UPDATE, mapping INSERT/DELETE or identity/email UPDATE, ledger identity/hash UPDATE, audit mutation,
retained-history deletion/truncation, persistent DDL, ownership, membership or grant option.

Database PUBLIC CONNECT/TEMPORARY defaults are separate operator policy, as in the worker role
contract. This object-grant template does not revoke global/database PUBLIC privileges or promise
to deny temporary tables. An actual temporary table transaction remains compatible with the
probe; permanent DDL and permission expansion are tested independently. Authored queries are
qualified and never execute client SQL. The private Ory database/network access policy remains
separately owned; this template grants nothing in another database.

## Read-only authority probe

NewAPIReadiness checks the expected Atlas revision/history, original login/backend identity,
strict login flags, no memberships/ownership, and the exact effective permanent relation/column
matrix, including PUBLIC privileges and grant options. It also checks required column existence,
unexpected sequence privileges, executable user SECURITY DEFINER functions and denied worker
function signatures. A table/column disappearing cannot silently shrink the expected matrix.
It performs no role creation, grants, migrations or provider calls.

internal/api.Run calls this probe before listening. Runtime HTTP readiness checks the Atlas
revision. The process test verifies refusal with the migration owner login and successful
startup with a restricted login. The native test runs the API and worker under separate
restricted logins and verifies committed provisioning through Ory. Real commit acknowledgment
loss is verified locally. See [transport-loss tests](provision-acceptance.md#commit-transport-loss).

## Prepared operator application

First apply accepted Atlas migrations. Provision a fresh LOGIN with NOSUPERUSER, NOCREATEDB,
NOCREATEROLE, NOINHERIT, NOREPLICATION, NOBYPASSRLS and no memberships. Credentials and database
CONNECT/TEMPORARY policy belong to separately authorized operator provisioning. Never reuse a
migrator/worker login or reconcile an unknown role by blindly applying additional grants.

After separately authorized production provisioning, a configured service can apply:

~~~sh
PGSERVICE=cms_admin psql --single-transaction --set=ON_ERROR_STOP=1 \
  --set=api_role=cms_api --file=db/roles/api.sql
~~~

The file has an identifier-quoted placeholder and no password. This is a prepared procedure,
not a production action performed by these changes. Runtime startup only validates grants. For an approved upgrade, quiesce API and worker
traffic before applying the new Atlas revision and updating the API login grants. The current
author grant update also revokes the former column-level UPDATE on the author ID. Start the
matching API and worker, verify readiness, then resume traffic. Exact readiness prevents
overlap across schema versions and prevents either API build from accepting the other grant
matrix. For rollback, use a compatible build against the new schema or restore the previous
database and grants from the approved backup with writes paused. Restarting an older binary
alone cannot restore service after the schema change.

## Actual local evidence

Run task test:integration -- -race -run '^TestAPIRole'.

An actual fresh restricted login commits and replays one complete bundle through the application/
pgx/sqlc path, reads locales and satisfies the probe.31 real SQL probes require42501 for private
worker effects, mapping identity/history/envelope changes and persistent DDL. Private STRICT functions
use non-null synthetic arguments: NULL calls can be folded without executing the function, so
they cannot prove an EXECUTE denial. No source credential or provider effect is used.

Twenty committed privilege/schema variations must fail readiness: missing grants/columns,
extra user/job rights, grant options, database/schema ownership/create, membership/login flags,
private/SECURITY DEFINER/owned functions, sequences and unrelated table reads. Root SET ROLE and
SET SESSION AUTHORIZATION cannot masquerade as the original API login. A missing updated_at
column initially returned ready; the new explicit expected-column check fixes that real RED.

Fixtures validate the explicit local base database, create their login before their owned
Atlas-migrated database, and apply the exact template inside a transaction. Cleanup closes owned
connections, drops that database (and its object grants), then drops only its ephemeral login.
It does not disable immutable history or use DROP OWNED in a shared database.

### Scoped tag writer

Tag commands lock the actor before receipt lookup, then the owning tag with
`FOR NO KEY UPDATE` before reading a shared or exact-locale head. A changed save writes
its scoped snapshot, refreshes affected search rows, inserts one redacted audit and completes
the receipt in the same transaction. No-op edits only complete the unchanged receipt.
Deferred commit failure returns no success and rolls back every effect.

The role requires UPDATE on tag identifier/head/timestamps, localized title/origin/head
and the tag unchanged-receipt flag; snapshot INSERT includes the retirement marker.
Existing installations must reapply the role script after the corresponding schema migration
before starting this API version. The exact read-only startup probe rejects missing or
extra privileges. Production role/schema changes retain their separate approval boundary.

### Tag history timestamp access

The tag history API additionally requires SELECT on `tag_revisions.created_at`. The
localized revision timestamp was already readable. No schema migration is required because
both columns already exist. Reapply the committed role script before starting this binary;
the exact startup probe rejects the previous grant set. Production changes need approval.

A rollback to the prior binary must restore its matching committed role grants before
startup; the prior exact probe rejects this additional column. No retained data is changed
by this grant revision. Local native tests use fresh owned roles; production upgrade and
rollback execution remain unverified.

### External link creation grant update

The link creation adapter requires column-level INSERT and SELECT on link heads and
snapshots, receipt completion columns, and the audit target column. Its URL uniqueness
trigger uses SELECT and UPDATE on the fixed registry's bucket_id. The registry trigger
permits no-op updates and rejects key changes. The regenerated readiness probe requires these grants. Apply the matching role template
before deploying this build. Restore the previous grant matrix before rolling back.

Verify the grant template and regenerated readiness query together in a disposable
database. The link creation integration tests cover replay, actor locking, deferred
commit failure, and denied mutations of history and the registry.
