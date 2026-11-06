# API command-acceptance database role

**What:** [api.sql](../../db/roles/api.sql) prepares exact permanent-object grants for a fresh API
login; [api_role.sql](../../db/queries/api_role.sql) and APIReadiness verify effective authority
read-only. **Why:** local acceptance needs actor locking and complete job/key/audit writes while
private worker transitions, existing-user authority changes and retained history stay denied.

## Capability boundary

| Object | Granted capability |
| --- | --- |
| locales | SELECT code/enabled/default/display/order/search configuration |
| cms_users | SELECT id/external id/email/role/active; UPDATE updated_at only for actor locking |
| jobs | SELECT complete envelope; INSERT id/kind/semantic key/payload/creator |
| idempotency_keys | SELECT; INSERT actor/operation/command/hash; UPDATE state/result/completion only |
| audit_events | SELECT; INSERT typed event columns, excluding creation-time override |
| job_attempts | SELECT job_id/attempt_number/finished_at/outcome only |
| Atlas history | SELECT version/applied/total/error |
| Schemas | USAGE public and atlas_schema_revisions |

PostgreSQL SELECT FOR UPDATE needs UPDATE on at least one column. The updated_at grant supplies
that requirement without allowing active/user_role mutation. Actual generated actor locking
fails42501 when this grant is removed. See [SELECT](https://www.postgresql.org/docs/18/sql-select.html).
Later disable/role commands must extend grants together with their application policy and
approved last-active-OWNER safety; those commands are not implemented by this role slice.

Deferred invoker-security checks read full linked job/key/audit records. Queue-head validation
counts attempts; retained-attempt validation also reads finished_at/outcome. Real commit first
failed42501 without these reads. Only those four attempt columns are granted: lease owner/expiry,
dispatch, provider request ID, retries and attempt writes remain inaccessible. Existing applied
migrations and invoker-security functions stay unchanged.

No private apply-result/failure/retry function EXECUTE is granted. There is no job state/payload
UPDATE, mapping INSERT/DELETE, active/role UPDATE, ledger identity/hash UPDATE, audit mutation,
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

This probe and template are locally verified. Current internal/api.Run still uses schema-only
readiness: P03.04c must wire the new probe before exposing the command mutation, update runtime
fixtures, and verify actual refusal/startup and native worker completion. Standalone role tests
do not claim that executable gate is already active. Real commit-acknowledgment-loss recovery
is verified locally. See [transport-loss tests](provision-acceptance.md#commit-transport-loss).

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
not a production action performed by these changes. Runtime startup must only validate grants.

## Actual local evidence

Run task test:integration -- -race -run '^TestAPIRole'.

An actual fresh restricted login commits and replays one complete bundle through the application/
pgx/sqlc path, reads locales and satisfies the probe.31 real SQL probes require42501 for private
worker effects, authority/history/envelope changes and persistent DDL. Private STRICT functions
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
