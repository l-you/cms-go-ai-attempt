# Claimed job supervision

What: application LeaseRunner supervises one already committed claim and its executor.
Why: ownership renewal, cancellation and local goroutine lifetime must compose with real
provider/storage effects before a worker poll loop is introduced.

## Contract

NewLeaseRunner takes a JobExecutor, JobHeartbeater and validated LeaseDuration. Grant must be
at least 3 whole milliseconds; the interval and maximum heartbeat call duration are a whole
millisecond third of the grant. No worker process defaults are implied by these constructor
arguments. Run requires an outer deadline and rejects simultaneous use of the same runner.

The caller supplies separate exclusively owned idle connections for executor and heartbeat.
Initial exact renewal must succeed before execution starts. Every renewed snapshot must remain
valid, retain job/owner/kind/attempt, preserve expiry and remain locally unexpired. Storage still
makes every actual dispatch/result decision with fresh database fences.

A timer watchdog cancels execution at the latest accepted expiry independently of synchronous
heartbeat cleanup. Parent cancellation, heartbeat refusal/error and expiry stop further local
execution and join the executor before returning. Ports must honor cancellation, including their
bounded I/O cleanup; the runner does not abandon an uncooperative port. Keep worker/DB clocks
synchronized for the local watchdog; database fences remain authoritative.

JobExecutor returns nil only for verified durable completion. That result can win a concurrent
heartbeat refusal or cancellation; arbitrary work returning nil violates the port contract.
Nonnil results retain stop causes on every select branch, including custom parent cancellation.
Diagnostics expose only a stable error; errors.Is preserves the underlying classification.

## Worker PostgreSQL pool

OpenWorker constructs a distinct 2..20 connection pool. URL hints cannot lift the selected
maximum or minimum/idle bounds. Identity execution uses two acquired connections, released only
after Run joins work. No caller transaction may surround a storage port operation.

Worker connections use 3s connect timeout, no minimum/idle floor, 32-entry statement/description
caches, UTC, application_name=cms-worker and a 5s server statement_timeout. Protocol CancelRequest
starts immediately on cancellation, with a 1s network deadline fallback. The pinned driver's
cancellation cleanup also includes its own reuse guard. The API pool is unchanged.

The original default pgx watcher returned while actual PgSleep remained active. Native acceptance
now uses this production worker pool and observes real PgSleep start/stop, not merely a client
error or last-query text. The server statement bound remains a separate limit on SQL execution;
no instantaneous global shutdown guarantee is inferred from a disconnected client.

## Evidence and checks

- Synctest covers scheduling beyond the original grant, renewal refusal, independent expiry
  during heartbeat cleanup, join, bounded calls, malformed renewals, exclusive Run use, invalid
  context/configuration and cancellation-cause preservation. It performs no real I/O.
- Actual PostgreSQL uses one execution connection, one heartbeat connection and an independent
  observer. Work finishes after the original grant with retained success, cannot be reclaimed
  during maintenance, and cancellation releases actual SQL work without inventing success.
- Actual native Ory runs through a deliberately delayed forwarding proxy. Its real identity
  create, mapping and job/attempt success complete after the original grant under renewal.
- Worker URL hints cannot inflate the pool; live PostgreSQL reports enforced statement timeout,
  service name and timezone. Fixture ownership and private worker-role provisioning are separate.

Shared-database native package suites run sequentially, matching Woodpecker steps. For a combined
command use go test -p=1 -tags=integration -race; this preserves contention within each test.
Package-parallel acquisition exhausted the shared fixture-lock budget before job operations;
no operation timeout or assertion was changed.

Run go test -race ./internal/application -run TestLeaseRunner and
task test:integration -- -race -run 'Test(LeaseRunner|WorkerPool)' plus
task test:integration:ory -- -race -run TestLeaseRunner.
[Synctest](https://pkg.go.dev/testing/synctest) supplies deterministic internal timing only.
The installed pgx source is inspectable with
go doc -src github.com/jackc/pgx/v5/pgconn.CancelRequestContextWatcherHandler.HandleCancel.

## Remaining boundary

LeaseRunner itself does not poll jobs, persist failure classifications, schedule retries,
quarantine expired dispatched work or compose a private worker process/role. Typed provider
evidence and durable retry primitives are verified separately below; full outcome policy, actual
process kill/restart/shutdown and full product/resource acceptance remain pending. No production action is authorized by this runbook.

## Positive provision reconciliation

IdentityExecutor may perform one read-only stable-command lookup after an uncertain Create
or a uniqueness conflict while its caller context remains active. Only verified command/email/
schema/state/identity facts can proceed to atomic ApplyProvision. Missing/error lookup retains
the original uncertainty and cannot authorize another Create. Rejection and rate-limit evidence
do not trigger this extra lookup; the existing conflict path remains explicit.

Real native Ory tests forward the actual create then drop its accepted reply before the client
can read it. Positive lookup produces one mapping and retained success with exactly one POST.
Dropping the subsequent positive lookup reply too leaves no mapping; explicit FailUnverified
records unknown with the marker retained. Direct native Admin lookup confirms the provider
identity actually exists. Neither terminal outcome can be automatically claimed again.
This is same-claim read-only reconciliation, not expired-dispatch replay or a worker poll loop.


## Retry component composition

PlanIdentityRetry is the typed no-effect eligibility gate; JobRetryScheduler durably releases
the current claim into QUEUED with a retained failed head. No worker sleeps through backoff.
Native Ory acceptance proves429 admission without a provider creation, no early claim and one
actual creation after a2s provider minimum with a fresh owner. See
[job persistence](job-persistence.md#typed-eligibility-and-fenced-scheduler) for exact fences and
negative controls. This composition explicitly invokes the gate/scheduler; it is not yet an
outcome wrapper inside LeaseRunner or an unattended poll loop. Next policy must distinguish
verified completion, permanent rejection, eligible no-effect retry, uncertain current dispatch,
lost ownership and caller cancellation without treating a queued claim settlement as provider
success.
