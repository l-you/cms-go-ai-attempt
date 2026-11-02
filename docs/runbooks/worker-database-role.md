# Private identity worker database role

What: [identity-worker.sql](../../db/roles/identity-worker.sql) defines the explicit object grants
for a fresh dedicated identity-worker login. Why: runtime workers need the implemented fences
and mapping writes, while schema management and existing CMS authority stay separately owned.

## Trust and capabilities

The private worker validates immutable accepted commands and provider proof before creating new
CMS mappings. Existing functions remain SECURITY INVOKER. Their required table/column permissions
are explicit; the worker is trusted to insert new mappings and perform job transitions.

| Object | Allowed capability |
| --- | --- |
| jobs | Read commands; update state/count/lease/time/error/next-run columns |
| job_attempts | Read history; insert claim columns; update lease/dispatch/outcome/retry columns |
| cms_users | Insert id/external id/email/role/active; SELECT id for RETURNING |
| Atlas history | Read version/applied/total/error for schema readiness |
| Private functions | Execute exact apply-result, active-failure and retained-retry signatures |
| Schemas | USAGE on public and Atlas metadata |

No job-envelope insertion/deletion, payload/kind change, retained-owner mutation, history deletion,
existing-user update/delete, unrelated email/content reads, persistent DDL, role elevation or
Ory-database access is granted. Database PUBLIC defaults remain operator policy; the template
only adds these named object grants and does not reconcile unknown pre-existing permissions.

PostgreSQL supports column-level INSERT/UPDATE grants. RETURNING additionally requires SELECT
on returned columns, so mapping needs only SELECT(id), not existing-user PII reads.
See [INSERT](https://www.postgresql.org/docs/18/sql-insert.html) and
[GRANT](https://www.postgresql.org/docs/18/sql-grant.html).

## Prepared operator application

Apply migrations through006 first. The operator provisions a fresh role with LOGIN,
NOSUPERUSER, NOCREATEDB, NOCREATEROLE, NOINHERIT, NOREPLICATION, NOBYPASSRLS and no memberships.
Credentials and exact database CONNECT grants belong to the deployment secret/access policy.
The application never creates roles, grants privileges or runs migrations at startup.

After separately authorized production provisioning, a configured libpq service can apply:

```sh
PGSERVICE=cms_admin psql --single-transaction --set=ON_ERROR_STOP=1 \
  --set=worker_role=cms_identity_worker --file=db/roles/identity-worker.sql
```

The psql placeholder quotes the role name as an SQL identifier. The file contains
no password. This command is prepared, not executed against production by this implementation.
API/Ory roles remain separate; no worker membership is granted to the API role.

## Local evidence

Owned fixtures create a fresh ephemeral login with the exact script, use its actual connection
credentials and roll back/drop only their own records/roles. All polling tests now use this role
through the real two-connection worker pool. Native success/readiness/claim/heartbeat/mapping,
durable retry, known/uncertain failure, deactivation, quarantine and SQL recovery pass.

Nineteen actual SQL probes require42501. WHERE false prevents accidental data writes while
PostgreSQL still performs ACL checks; a temporary extra UPDATE(payload) grant makes the denial
test fail (RED0.050s), then the exact script is restored. Closed-attempt UPDATE is an allowed
column capability but still fails23514 under immutable-history triggers. Actual Ory database
connection is denied42501; role flags and memberships are checked separately.

Run task test:integration:ory -- -race -run 'TestIdentityWorkerRole|TestIdentityPoller'.
Production application, startup role validation, private executable/config/reporting, actual
kill/restart/shutdown and a worker resource report remain separate next gates.
