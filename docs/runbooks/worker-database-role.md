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
Startup role validation is verified locally below. Production application remains separately authorized; the identity worker resource report is
[measured locally](../reports/p03-worker-resource.md).
The private executable/reporting, SIGTERM and actual kill/restart are verified in the
[worker execution runbook](worker-execution.md#private-identity-process).


## Read-only startup validation

What: IdentityWorkerReadiness first verifies exact schema006 and complete error-free Atlas history,
then checks authenticated/effective login identity, role attributes/memberships/ownership and
effective service column/function capabilities. Why: accidentally supplying owner/API credentials,
extra direct grants or indirect elevated functions must refuse work before claiming or contacting Ory.
No role creation, grants, migrations or repair occur at startup.

The session must match its pg_stat_activity backend user, not merely current_user/session_user:
owner credentials switched with SET ROLE or SET SESSION AUTHORIZATION still refuse. Queries
qualify catalog objects/functions. Required column grants must match exactly, without grant options;
persistent schema/object ownership or creation and executable user SECURITY DEFINER routines refuse.
See PostgreSQL18 [session information](https://www.postgresql.org/docs/18/functions-info.html) and
[backend activity](https://www.postgresql.org/docs/18/monitoring-stats.html#MONITORING-PG-STAT-ACTIVITY-VIEW).
This validates current service capabilities; normal catalog access and database CONNECT/TEMP/PUBLIC
defaults remain deployment-owned. Later grants/schema changes require revalidation/restart and review.

Native startup tests prove restricted-role success and owner/API/identity-switch refusal, extra
payload/email/grant-option access refusal, missing mapping/function grants, owned schema refusal
and executable definer refusal. Polling fixtures run this guard before any claim/provider work.

## Private configuration contract

LoadWorker accepts only the worker CMS keys below plus CMS_ENV. API and worker key sets are
disjoint. DATABASE_URL and CMS_DATABASE_URL never supply a worker fallback. Database credentials
must be an explicit PostgreSQL URI with a username, either CMS_WORKER_DATABASE_URL or
CMS_WORKER_DATABASE_URL_FILE; presence of both keys is rejected even when one is empty.
The bounded secret-file reader is reused; errors never print file paths or secret values.

URI query keys are limited to sslmode, sslrootcert, sslcert, sslkey and sslpassword, once each;
runtime option/role injection through URI parameters is rejected. Pool-owned settings remain
enforced by OpenWorker. Configuration/Secret value formatting is redacted.

CMS_WORKER_ORY_ADMIN_ORIGIN is required and canonical HTTP/HTTPS without credentials, path,
query or fragment. Private HTTP permits service-network Ory; actual network isolation is enforced
by deployment, not inferred from a hostname. API composition still has no Admin dependency.

| Duration key | Default | Maximum |
| --- | --- | --- |
| CMS_WORKER_LEASE | 3s | 60s |
| CMS_WORKER_IDLE_WAIT | 250ms | 60s |
| CMS_WORKER_ERROR_WAIT | 1s | 60s |
| CMS_WORKER_STORAGE_TIMEOUT | 3s | 5s |
| CMS_WORKER_CLAIM_TIMEOUT | 30s | 2min |
| CMS_WORKER_ORY_TIMEOUT | 2s | 5s |
| CMS_WORKER_STARTUP_TIMEOUT | 5s | 5s |

Durations are positive whole milliseconds; lease minimum3ms supports bounded thirds for heartbeat.
Error wait must be at least idle wait. These are configuration bounds, not a successful-completion
guarantee: storage/provider work may be canceled and durable dispatch evidence remains authoritative.
The private executable applies this contract before work; see the worker execution runbook for
actual process evidence and the separate identity resource report.

## Private post retention role

[post-retention-worker.sql](../../db/roles/post-retention-worker.sql) is the
grant manifest for a separate restricted LOGIN. Apply Atlas through
`20261113001900` before applying this template. It grants schema usage,
four Atlas readiness columns, and EXECUTE on three fixed-kind functions
for claim, heartbeat and a leased prune batch. The SQL routines restrict
claims to kind 12 and take the prune target from the stored job payload.

Startup readiness checks the exact grants and Atlas head. It rejects owner
credentials, memberships, table access outside Atlas, missing functions and
unexpected privileged routines. Two separate connections are required where
the private process supervises a lease. Run the real PostgreSQL checks with
`task test:integration -- -race -run ^TestPostRetentionWorker`.

## Media verification completion

Atlas migration 20261113002900 adds the immutable upload completion receipt
and the restricted completion function. Apply
[the media role template](../../db/roles/media-worker.sql) only to a dedicated
private media login after Atlas 20261113003000. It grants schema/revision
readiness access and permits claiming, renewing, loading accepted work,
completing and failing kind-11 tasks through named functions. The role
cannot directly read or write jobs, uploads, blobs and media, call the shared
lease helpers or invoke retention actions. The media process validates the exact role
grant profile before polling, with a separate check on each connection.
