# Identity job persistence

What: strict local PostgreSQL job envelopes and retained attempts.
Why: accepted work and lease history must survive worker failure without an untyped payload.
Owning decision: [ADR-0004](../adr/0004-media-and-external-effects.md).
Schema semantics: [data model](../specs/data-model.md).

## Current boundary

Required Atlas revision: 20261102000600. Apply with `task migration:apply` only to the configured
local development database, then rebuild the API with `task build:api`. Production migration is
a separate authorized release step. API startup never migrates.

This section covers the identity kinds 9/10. Later migrations add kind 12
for post retention and kind 11 for media verification. The identity worker
claims its own kinds. A dedicated media worker remains a separate gate.

| Kind | Exact immutable payload | Semantic key |
| --- | --- | --- |
| 9 PROVISION_IDENTITY | commandId canonical UUID, canonical email, numeric role 1/2 | email |
| 10 DEACTIVATE_IDENTITY | identityId canonical external UUID | identityId |

Payloads reject missing/extra keys, JSON nulls/wrong types, string/decimal roles, unknown roles,
invalid UUIDs and noncanonical email. Serialized JSON is capped at 16 KiB. No password, cookie,
hash or provider credential belongs in a job payload. The external identity UUID belongs to Ory;
it deliberately has no cross-database foreign key. The optional creator has a local CMS FK;
NULL is reserved by the application contract for explicit system/bootstrap operations.

## Data integrity

Active QUEUED/RUNNING jobs have unique (kind, semantic key). Command identity, payload, creator
and creation time are immutable; terminal job records cannot be edited. Current lease shape is
bounded by 60 seconds after updated_at. Bounded identity polling is verified in the worker runbook;
the executable private worker process remains a separate gate.

The generated current_attempt points to an actual row by deferred FK. A second composite FK
binds its lease owner. Every claim token is unique across all attempts; a process ID is insufficient.
Deferred consistency checks require complete numbered history, one matching active head and
closed non-head attempts. Outcome values are NULL while active or terminal job states 3/4/5/6.
Failure classes are1 LEASE_EXPIRED,2 KNOWN_FAILURE,3 UNCERTAIN_EFFECT and4 RETRYABLE_NO_EFFECT. The active failure
completion section below defines their strict state/dispatch/time pairs. New causes require a
migration and domain type.

Closed attempts are immutable. Direct attempt deletion while its job exists is rejected.
Deleting the whole job deliberately cascades its aggregate, including attempts; this is an
explicit administrative deletion boundary, not a runtime deletion API. Runtime worker grants
and operational deletion controls remain pending. Tests run in owned transactions and roll back.

Compound nullable checks use IS TRUE. PostgreSQL otherwise accepts null CHECK results, as both
the real regression test and [PostgreSQL constraints documentation](https://www.postgresql.org/docs/18/ddl-constraints.html#DDL-CONSTRAINTS-CHECK-CONSTRAINTS)
confirm. Cross-row consistency uses deferred triggers/FKs, not a mutable cross-row CHECK function.
Initial applied migrations stay unchanged; detected defects were fixed with subsequent migrations.

## Verification and remaining work

Run `task migration:replay`, `task generate:check`, and
`task test:integration -- -race -run TestJobSchema` inside the existing Dev Container.
Tests cover typed payload insertion, deduplication, immutable commands, NULL lease rejection,
replaced active attempts, closed attempt mutation, direct deletion and aggregate cascade.

P03.03b1 is schema evidence. P03.03b2a/b add queued claim and expired-undispatched reclaim below.
Heartbeat and successful completion are verified below; worker execution remains pending. Never infer valid ownership
from state alone.


## Atomic queued claim

The application JobClaimer port returns copied validated Lease facts and an explicit presence flag.
The current adapter requires an exclusively owned idle pgx connection (direct or acquired from a
pool); the caller owns acquisition/release. An existing caller transaction is rejected, so the
single SQL statement and deferred constraints commit before ownership returns.

ClaimReadyJob selects one eligible requested-kind row ordered by priority, next_run_at and ID
with FOR UPDATE SKIP LOCKED. A materialized clock instant depends on that locked candidate.
Job lease fields and the new retained attempt use the same grant/expiry values. Duration inputs
are whole milliseconds in 1..60000; the core lease checks UUIDv7 job/owner, positive attempt and
the bounded grant. It remains a fencing snapshot; dispatch/completion must recheck the database.

Real tests use 20 independent DB connections contending for one committed job: one winner and one
attempt. A different connection sees its committed record after return. A held row is skipped
while its lock remains; removing SKIP LOCKED would block until the test context expires. Tests
also cover priority, distinct owners across jobs, scheduled/kind exclusion, cancellation and invalid
arguments. Run task test:integration -- -race -run TestJobClaim.

The first real max-duration test caught separate clock reads producing a fractional-millisecond
grant; the one-instant query fixes that mismatch. This does not establish heartbeat, completion,
external effects or worker process restart acceptance.


## Expired undispatched reclaim

ClaimReadyJob also selects expired RUNNING work only when its current attempt has no dispatch.
It closes that attempt as FAILED / LEASE_EXPIRED, retains its immutable record and inserts the
next attempt with a fresh UUIDv7 owner in the same statement. The replacement depends on the
successful close; no replacement is written if the attempt gained a dispatch marker concurrently.
All runtime attempt writers must lock the job first, then the attempt. The adversarial marker
test deliberately bypasses that future protocol to verify the UPDATE still rechecks dispatch.

Run task test:integration -- -race -run TestJobReclaim. Real database time, retained outcome,
post-dispatch exclusion, twenty-connection contention and an independently committed marker
while reclaim is actually waiting on a PostgreSQL lock are covered. Five repetitions and the
joint native regression checkpoint pass. This storage change does not add a dispatched-expiry
sweeper, heartbeat/completion fences or a worker loop.


## Fenced heartbeat

The JobHeartbeater port renews an exact job/kind/owner/attempt through JobLeaseManager and its
exclusively owned idle connection. HeartbeatJob materializes the locked RUNNING job, then its exact open head attempt before reading
clock_timestamp(). An already expired owner receives no lease, even if the call started earlier.
The statement commits matching job/attempt expiry before return. Owner and attempt number stay
stable. Requested grants are whole milliseconds through 60 seconds; a shorter request keeps the
existing expiry and grant timestamp, preserving a valid copied Lease snapshot.

Run task test:integration -- -race -run TestJobHeartbeat. Real fixtures cover committed matching
rows, no shortening, stale/reclaimed owner, exact IDs/kind/ordinal, invalid input, caller transaction
denial, cancellation and actual lock waiting across expiry. Replacing the checked clock with
statement_timestamp() makes the latter test fail; the production query was restored and regenerated.
Materialized dependencies and RETURNING pass changed values between modifying CTEs, rather than
assuming textual execution order; see [PostgreSQL WITH](https://www.postgresql.org/docs/18/queries-with.html)
and [READ COMMITTED locking](https://www.postgresql.org/docs/18/transaction-iso.html).

Successful completion and dispatch permission are verified below. Worker execution/restart and
provider effects remain separate pending gates.


## Fenced successful completion

JobCompleter.Succeed is a storage primitive. The application must validate actual effect/result
evidence before requesting it. CompleteJob locks the exact RUNNING job/kind/owner/attempt, then its open head attempt, then
captures clock_timestamp and rejects expired ownership. It atomically sets job and retained
attempt to SUCCEEDED with one finish instant and clears the job lease. Existing dispatch facts
remain immutable. The idle-connection requirement keeps caller transactions from returning an
uncommitted success. A copied old snapshot cannot complete a reclaimed job.

Run task test:integration -- -race -run TestJobCompletion. Tests use twenty independent connections
and observe exactly one successful result; retries return false. A separate connection sees the
committed matching job/attempt, and terminal heartbeat is denied. Expired/wrong/reclaimed tokens,
actual lock waiting across expiry, invalid configuration, caller transactions and cancellation
are covered. The pre-lock statement_timestamp negative control fails the expiry test.

This does not prove that any provider effect occurred. Dispatch permission is verified below;
expired dispatched reconciliation, actual worker lifecycle/crash restart and private identity
workflows remain pending.


## Fenced dispatch permission

JobDispatcher.MarkDispatched uses the same idle-connection and exact lease validation as success.
It locks the current RUNNING job, then its exact open undispatched head before reading DB time;
it marks that attempt only
if dispatch is still absent and the locked job lease is fresh. True returns after marker commit,
once per attempt; false/error forbids an external call. An expired marked attempt is excluded
from automatic claim/replay. This is durable permission, not proof the provider received a call.

The locked job expiry is authoritative. An additional expiry predicate on the attempt's older
statement snapshot incorrectly rejected a dispatch waiting across the previous expiry while
heartbeat renewed the job. Review found the race; an actual uncommitted HeartbeatJob/lock-wait
regression reproduced it, then passed after removal. Deferred schema invariants bind the current
attempt expiry to the job. See [READ COMMITTED locking](https://www.postgresql.org/docs/18/transaction-iso.html).

Run task test:integration -- -race -run TestJobDispatch. Tests preserve actual twenty-connection
contention, independent-observer marker visibility, exact tokens, expiry/reclaim, no marked replay,
caller transaction/cancellation and lock waits. The wrong pre-lock clock negative control fails.
Common fixture bodies now serve named dispatch and completion tests without dropping assertions.

Typed command loading is verified below. Provider calls, dispatched-expiry reconciliation and
worker crash/restart remain pending. Never interpret a marker alone as successful or safely
repeatable work.


## Typed identity input reads

IdentityJobReader.ReadIdentity returns a closed copied IdentityCommand. Provision exposes a
validated command UUID, normalized Email and numeric Role; deactivate exposes a validated external
UUID, including Ory UUIDv4. Wrong variant access returns no value. SQLC projects the exact scalar
fields from strict persisted JSON, and the adapter validates before crossing into application/core.
No raw JSON, credentials or provider DTO reaches the worker port. Both command and extracted
provision input redact ordinary/Go-syntax diagnostic formatting.

The query requires matching RUNNING job/kind/owner/attempt. Input is immutable, so reading it
does not lock or prove current expiry. Expired but unreclaimed input can still be read; the fresh
dispatch fence must independently deny an expired owner. Reclaim replaces the owner, making old
claim reads absent. Completion similarly removes the running mapping. No read authorizes I/O.

Run go test -race -cover ./internal/core/jobs and
task test:integration -- -race -run TestIdentityJob. Real fixtures cover both variants, exact
claims, stale replacement, unsupported kinds, cancellation/transaction guards and invalid stored
mailbox refusal without a dispatch marker. The strict core mailbox parser can reject input that
passes the database's coarser mailbox shape check; no invalid value crosses this boundary.

Worker/provider execution and complete provisioning acceptance remain pending.


## Atomic provision-result application

IdentityResultWriter.ApplyProvision accepts a copied lease, expected immutable command UUID/
email/numeric role, and an already verified external identity UUID. Caller/provider evidence is
application-owned; storage never performs network calls. The adapter requires an exclusively
owned idle connection, rejecting caller transactions so successful return follows commit.

Atlas 20261102000400 adds SECURITY INVOKER apply_provision_identity_result with a fixed pg_catalog search
path. It locks the exact current kind9 claim and compares expected command facts. A tentative
UUIDv7 CMS mapping uses INSERT ON CONFLICT DO NOTHING; it never updates existing role, email or
active state. The current open attempt is locked next. After both potential unique/attempt lock
waits, actual clock_timestamp must still precede lease expiry. Only then are job and retained
head completed with one finish instant.

Every ownership loss after insertion raises the function-reserved CM001 inside a local
exception block. Catching it rolls back tentative writes before returning lease loss. A normal
RETURN there would retain an inserted mapping; the actual negative control demonstrates this.
See [PostgreSQL exception rollback](https://www.postgresql.org/docs/18/plpgsql-control-structures.html#PLPGSQL-ERROR-TRAPPING).
SQL outcomes are closed smallint values: 1 lease lost, 2 applied, 3 existing mapping collision.
The adapter rejects unknown outcomes and returns a safe conflict without overwriting authority.
Role is approved immutable command data; this primitive never infers bootstrap authority.

PUBLIC EXECUTE is revoked. A real restricted API fixture role has no function privilege and
receives42501 on an actual call. Private worker-role grants remain part of worker composition;
API configuration must never gain this capability. Applied migration source/checksums stay
immutable. The controlled faulty function was restored in the local database from that source.

Run task migration:replay, task generate:check and
task test:integration -- -race -run TestIdentityJobApply. Tests observe committed mapping and
retained success from a second connection; twenty connections produce one applied mapping.
Exact lease/command, invalid/pre-canceled/caller-transaction, email/identity collision, and actual
job/unique/attempt waits across expiry are covered. Controlled missing rollback leaks one row
and fails; restored implementation passes. Local jobs/attempts/users return to 0/0/0.

Actual worker/provider/result composition, error reconciliation, owner/bootstrap mutations and
crash/restart remain pending. This storage proof does not establish complete provisioning.


## Claimed identity executor

What: application IdentityExecutor executes one already committed typed kind9/10 claim.
Why: compose verified provider effects with fresh storage fences without moving Admin access into
the API or claiming a durable worker before its lifecycle exists. The caller supplies exclusively
owned idle storage ports, a bounded context and lease maintenance. This component starts no loop,
timer or goroutine; do not wire concurrent pgx use through that single connection.

Provision first resolves stable command UUID plus expected email. Lookup errors never trigger
creation. Absence requires successful fresh MarkDispatched before Create. A create conflict
requires one verified lookup; uniqueness by itself cannot authorize mapping. Verified results use
atomic ApplyProvision. A known existing identity needs no new external mutation/dispatch.

Deactivate requires fresh dispatch before provider I/O, then Succeed only after the target is
verified inactive. Missing target is an explicit error; no success is invented. This executor
never changes local roles/active state. Ordinary failures expose stable redacted errors while
retaining errors.Is classification. Lost ownership never authorizes a further effect/completion.

Native integration tests exercise create/mapping, existing command, real session invalidation,
actual expired dispatch refusal, and SQL cancellation after provider creation. The cancellation
fixture observes its exact backend blocked on mapping SQL, cancels it, and observes the wait end
before releasing the table lock. A new connection reuses the still-unexpired same claim and
resolves the existing Ory identity, then commits mapping/success. This is same-lease recovery,
not process restart, expired marked-attempt recovery, or a new attempt.

Run task test:integration:ory -- -race -run TestIdentityExecution. Typed application policy
fixtures cover lookup/dispatch/conflict/ownership/error refusal alongside native I/O. Bypassing
the dispatch refusal deliberately creates a native identity and fails the expiry regression;
the production guard is restored before verification. Polling, heartbeat composition, permanent/
ambiguous error transitions and actual kill/restart remain required c3b2/c3c work. Do not launch
this component as an unattended worker or automatically replay a dispatched expired attempt.

## Active-owner failure completion

What: JobFailureWriter.Fail persists an evidence-classified failure through fail_owned_job under
Atlas 20261102000500. Why: a durable worker needs distinct known failure and uncertain external
outcome without inventing success, logging provider diagnostics or enabling automatic replay.

| Class | Job/attempt outcome | Required timing and dispatch |
| --- | --- | --- |
| 1 LEASE_EXPIRED | FAILED before dispatch, OUTCOME_UNKNOWN after dispatch | expiry-only reconciliation; not accepted by Fail |
| 2 KNOWN_FAILURE | FAILED | current unexpired lease; no completed effect or verified result rejected |
| 3 UNCERTAIN_EFFECT | OUTCOME_UNKNOWN | current unexpired lease and persisted dispatch marker |

Classes are strict numeric core values plus PostgreSQL state/class/dispatch/time checks.
Fail accepts only 2/3. It locks the exact active job, then the exact open head attempt, reads
clock_timestamp after both waits and refuses ownership at or after expiry. Job/head terminal
state, class and finish instant commit together; the lease is cleared and marker/history stay
immutable. False is not success. Caller-owned idle connections reject enclosing transactions.

The primitive does not infer remote outcomes from arbitrary errors. Provider status/effect
classification, retry limits/backoff, lease maintenance and process composition are pending.
Never choose KNOWN_FAILURE for an unverified possibly completed effect. OutcomeUnknown is
terminal and cannot be automatically claimed, converted to failed or replayed.

Real tests observe matching committed records from another connection, three valid known/unknown
dispatch combinations, twenty-connection single completion, exact/expired/reclaimed owners,
job and attempt lock waits, actual SQL cancellation before releasing the blocker and unchanged
ownership afterward, committed heartbeat renewal, strict malformed/null/time/state/class
rejection and immutable unknown quarantine. The restricted API role has no EXECUTE privilege
and actual invocation denies42501. PUBLIC execution is revoked; worker grants remain pending.

A DB-only early-clock negative control made the real attempt-lock expiry regression return true
and fail (0.537s). The original function was restored from immutable migration source in finally.
Successful completion had the same exposed gap: its real attempt-lock RED failed (0.530s).
CompleteJob now depends on locked job -> locked attempt -> actual clock before updating. It
intentionally uses the locked job expiry without comparing an older attempt expiry snapshot.
Actual committed-renewal tests cover success, failure and dispatch. Dependencies and RETURNING,
rather than textual CTE order, convey authority; see
[PostgreSQL WITH](https://www.postgresql.org/docs/18/queries-with.html) and
[READ COMMITTED locking](https://www.postgresql.org/docs/18/transaction-iso.html).

Run task test:integration -- -race -run 'TestJob(Failure|Completion)' plus native Ory
TestJobFailureFunctionIsNotPublic, task migration:replay and task generate:check.
This is terminal storage acceptance, not complete worker/retry/restart acceptance.


## Second-lock expiry for dispatch and heartbeat

What: MarkJobDispatched and HeartbeatJob now depend on locked job -> locked exact open head ->
clock. Why: their actual second UPDATE could otherwise wait across expiry after authority was
checked. New native attempt-lock tests reproduced both stale grants (joint RED1.032s). The
corrected queries reject them; dispatch/heartbeat native race x5 passes (16.206s). No applied
migration changed: this is query/codegen behavior with the existing005 schema.

Both queries use locked job expiry, without a stale attempt-expiry predicate. Existing actual
committed-renewal, concurrent/duplicate/invalid/stale-owner, no-shortening, marker retention,
reclaim exclusion and job-lock expiry regressions stay active. Fresh review found no issue.
Bounded lease runner, provider-specific error/retry policy, polling, worker private-role grants,
dispatched-expiry quarantine is verified below; actual process restart remains pending.


Claimed-job lease supervision and its dedicated protocol-canceling worker pool are documented in
[worker execution](worker-execution.md). Native SQL/Ory component evidence does not establish
polling, provider error/retry policy or actual worker process restart.

## Unverified effect settlement

What: JobUnverifiedFailureWriter.FailUnverified derives the terminal failure from the exact
current retained attempt. Why: a client error cannot establish whether a dispatch marker
committed, and reading its old snapshot can incorrectly claim no effect.

SettleUnverifiedJob locks the matching RUNNING job then its exact open head, retaining the
current dispatched_at value. It calls the existing private fail_owned_job fence: no marker
means FAILED/KnownFailure for this attempt; a marker means OUTCOME_UNKNOWN/UncertainEffect.
The inner function captures fresh DB time after both locks, atomically closes job/head and
clears the lease. False is ownership loss, never permission to choose a different outcome.
A copied expired initial snapshot can still refer to a renewed current owner; DB state decides.

This does not prove a provider identity never existed. It records whether this attempt could
have performed an authorized external mutation. Existing positive result/rejection evidence
must use its corresponding success/known-failure path instead of being discarded here.
No new migration or PUBLIC grant is added; the Atlas005 private function is reused.

Actual PostgreSQL covers both marker states, matching committed head/finish/class, duplicate,
exact/expired/reclaimed ownership, twenty-connection contention, both lock waits across expiry,
committed renewal, invalid/caller-transaction/canceled inputs and actual SQL cancellation.
A marker committed while settlement waits on the job must yield unknown. Removing the attempt
row lock makes its older statement snapshot yield FAILED/class2 instead of UNKNOWN/class3;
the real regression fails (0.056s), then authored SQL and sqlc are restored in finally.


## Durable retry schema and bounded claims

What: Atlas006 stores a failed no-effect attempt while its job waits QUEUED without a lease.
Why: backoff must survive process exit and preserve history rather than sleeping in worker memory.
See [ADR-0009](../adr/0009-retained-attempt-retry.md) for five-claim/1-2-4-8s/24h policy.

The private reschedule_owned_job function locks exact active job then open head, checks DB time
after both locks, and atomically writes class4 plus coupled retry metadata and queued next_run_at.
PUBLIC has no execute grant; restricted API-role tests verify actual permission denial. This
storage primitive cannot itself prove provider no-effect evidence. PlanIdentityRetry and the
sqlc JobRetryScheduler enforce typed eligibility/plan shape and current storage ownership
respectively; never invoke scheduling from a generic timeout outcome.

Raw SQL cannot shorten backoff, move queued next_run_at away from retained retry_at or claim
before actual DB due time even by forging a future grant. Closed history remains immutable.
Queued cancellation keeps the failed retry head; it never invents a canceled attempt.
ClaimReadyJob also bounds expired undispatched reclaim: at attempt5 it settles job/head to
FAILED/LEASE_EXPIRED and returns no lease. Thus found=false can include exhausted work settlement;
polling must not assume it means no state changed. Dispatched expiry remains excluded.

Run CMS_TEST_DATABASE_URL="$DATABASE_URL" go test -tags=integration -race -count=1
./internal/adapters/postgres -run TestJobRetrySchema, plus task migration:replay and generate:check.
Actual PostgreSQL tests cover due-time release/reclaim, distinct owners, retained dispatch,
queued cancellation, exhausted expired claims, forged short backoff/future claim and ordinary
failure requeue denial. Temporarily removing only exact backoff equality makes the raw attempt4
short-delay test fail because SQL wrongly succeeds (0.121s); original CHECK is restored and the
suite passes. Applied migration files are unchanged by the negative control.


## Typed eligibility and fenced scheduler

What: application.PlanIdentityRetry accepts only a validated identity-kind lease and valid
IdentityRetryable evidence with RetryAllowed=true. It preserves distinct budget/horizon errors.
Why: an ordinary rejection, invalid retry hint or uncertainty must not silently become replay.
Local expiry is not proof of current expiry after renewal; storage rechecks the current head.

JobRetryScheduler.ScheduleRetry requires a valid plan for the lease ordinal, an exclusively owned
idle connection and the private Atlas006 function through authored sqlc SQL. True returns only
after committed retained history and queued timing. A plan is copied scheduling data, never a
substitute for provider eligibility. False/error grants no new dispatch permission.

Real PostgreSQL covers independently observed committed queue/minimum/dispatch, invalid or
mismatched plan, exact/stale/reclaimed owners,20-connection contention, both locks across
expiry, concurrent committed renewal, caller transaction refusal and cancellation while blocked.
Temporarily using statement_timestamp instead of the post-lock clock wrongly accepts expired
owners through both locks (RED1.070s); original function restored from immutable006 and the
correct fence suite passes2.885s. No applied migration source or grant changes.

Native Ory test refuses the first POST at an owned forwarding admission boundary with429 and
Retry-After2 before calling Ory; direct actual Ory lookup confirms no identity. Scheduling releases
the claim, immediate Claim is absent, and actual DB due time permits attempt2/new owner. That
request forwards to actual Ory, creates one identity and atomically maps/succeeds in CMS. Both
retained attempts and exact2s provider minimum remain observable. Supervised outcome policy is
verified separately in the worker runbook; expired-marker quarantine is verified below.
Bounded identity polling is verified in the worker runbook; the private process remains pending.
This explicit primitive composition alone does not establish process recovery.

Run go test -race ./internal/application -run TestIdentityRetry and sequential native
go test -p=1 -tags=integration -race ./internal/adapters/postgres/... ./internal/adapters/ory/...
-run 'Test(JobRetry|IdentityRetry)' with CMS_TEST_DATABASE_URL set to the owned local database.


## Expired marked-attempt quarantine

What: JobExpiryReconciler.QuarantineExpired closes at most one requested-kind expired RUNNING
job and its current marked/open head as OUTCOME_UNKNOWN6/LEASE_EXPIRED1. Why: a process can
disappear after permission to dispatch; expiry cannot prove the provider did not accept the call.
No new lease, attempt or provider call is issued. Atlas006 already supports this strict result;
no migration or new SQL function/privilege is required.

The sqlc query selects earliest expiry/ID with FOR UPDATE SKIP LOCKED on the job, then locks
the exact current owner/ordinal marked head. Only then it captures the authorizing database
clock and rechecks expiry. One finish instant is committed on both records, clearing only the
job's active lease and retaining attempt_count, history and dispatch. It requires an exclusively
owned idle connection; false means no quarantine completed, never replay permission.

Fresh renewals, queued/terminal jobs, expired unmarked attempts and other requested kinds are
excluded. Concurrent held job locks are skipped; committed renewal remains authoritative.
Actual20-connection contention has one winner. Head-lock waiting uses a finish-time lower bound
captured before release; substituting statement_timestamp incorrectly timestamps before locking
(RED0.151s). Authored SQL restored in finally and sqlc regenerated; correct suite passes2.636s.
Cancellation must release actual blocked SQL before the held head is released.

Native Ory acceptance forwards one real Create then drops its accepted reply and lookup reply.
Direct provider lookup proves the identity exists while CMS mapping is absent. After actual
lease expiry, quarantine persists matching unknown head/job and subsequent claim is absent.
The actual restricted API role receives SQL42501 trying this operation. This is component
recovery evidence; actual process kill/restart and unattended polling remain separate gates.
Run PostgreSQL/native Ory integration tests matching TestJobQuarantine with race detection;
shared native fixtures use -p=1 -parallel=2. Applied migrations remain unchanged.
