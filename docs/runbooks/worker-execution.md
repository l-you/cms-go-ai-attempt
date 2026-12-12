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

JobExecutor returns nil only for verified durable claim settlement: terminal success/failure/
unknown or retained queued retry. It never implies an external effect succeeded. That result
can win a concurrent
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
command use go test -p=1 -parallel=2 -tags=integration -race; this preserves contention within each test.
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
evidence, durable outcome policy and expired-marker quarantine are verified separately below;
actual process kill/restart/shutdown and identity resources are verified below; full product acceptance remains pending. No production action is authorized by this runbook.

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
negative controls. This component test explicitly invokes the gate/scheduler. The supervised
outcome wrapper composes those ports inside LeaseRunner; the bounded poller is verified below. Policy distinguishes
verified completion, permanent rejection, eligible no-effect retry, uncertain current dispatch,
lost ownership and caller cancellation without treating a queued claim settlement as provider
success.


## Supervised identity outcome policy

What: IdentityOutcomeExecutor wraps IdentityExecutor with explicit durable claim settlement.
Why: one owned claim needs one committed outcome before supervision/polling can advance safely.
Terminal failure/unknown and queued retry are claim settlements; nil never means an errored
provider call succeeded. Actual job state remains authoritative to consumers.

| Result evidence | Durable action |
| --- | --- |
| Verified inner completion | Preserve its committed result |
| Explicit provider rejection, absent target or rejected CMS mapping | Fail/KnownFailure |
| Valid retryable no-effect response with eligible bounded plan | ScheduleRetry |
| No-effect response with exhausted budget, invalid hint or unsupported horizon | Fail/KnownFailure; no shortened retry |
| Uncertain/unclassified or multiple-operation causes | FailUnverified from current locked dispatch |
| Parent canceled or explicit ownership loss | Return redacted error; no new settlement write |
| Storage false/error | Return ownership loss/error; never fabricate settlement |

Decisive response evidence is sealed to IdentityFailureError through a package-private method
and independently validated. A public Evidence method on an unrelated error grants no authority.
Traverse outer evidence first, preserving value/pointer order. Unary errors.Join(nil,cause)
wrapping is transparent; multiple operation causes cannot select a later lookup429 as proof
an earlier Create had no effect. All arbitrary diagnostics stay redacted with causes retained.

Native acceptance uses the actual two-connection worker pool and LeaseRunner: delayed successful
creation beyond original900ms lease,400 admission without a provider identity,429 durable2s wait
followed by one real Create under a fresh owner, and accepted-create/lookup reply loss settled
unknown with a real identity but no CMS mapping. Cancellation after actual POST admission joins
I/O and leaves the marked attempt unresolved for expiry quarantine; it cannot settle success or
automatically reclaim. No HTTP provider success response is mocked.

The cancellation fixture drains its owned request body before waiting for request cancellation.
Without draining, net/http cannot observe the peer disconnect while the handler waits; stack
capture confirmed that local fixture shutdown hang. No timeout/assertion was weakened to hide it.
Run go test -race ./internal/application -run TestIdentityOutcome, then real native
go test -tags=integration -race ./internal/adapters/ory -run TestIdentityOutcome with the explicit
local CMS_TEST_DATABASE_URL. Quarantine and identity polling are verified below; private process remains pending.

Native Ory Taskfile and Woodpecker commands use -parallel=2 to book shared fixtures. An
unbounded case schedule exhausted the5s advisory acquisition before tested operations; all
operation bounds and internal20-connection contention assertions stay unchanged.


## Expired marked work

JobExpiryReconciler.QuarantineExpired provides bounded one-row storage reconciliation for a
worker that stopped after dispatch permission. It atomically records unknown/lease-expired
without creating a replacement claim or invoking a provider. The supervised cancellation test's
unresolved marked state can therefore be recovered safely once expiry is real. Fresh renewal
and stale retained attempts cannot be overwritten. See the
[job persistence runbook](job-persistence.md#expired-marked-attempt-quarantine) for actual DB
locks/time/cancellation and accepted-native-effect proof.

The bounded identity poller below composes this primitive before claims. Private role/process
wiring and actual kill/restart are now verified below; storage recovery alone is not process recovery.


## Bounded identity polling

What: IdentityPoller alternates provision9/deactivate10, quarantines at most one expired marked
head, then claims and supervises one job of that kind. Why: accepted queued commands must
advance without losing lease/failure semantics or starving deactivation behind a creation backlog.
A verified claim settlement can continue immediately; idle waits and failure backoff are
cancellable. Every error rotates to the other kind after backoff, never rerunning the same lease.
A claim absence may include exhausted undispatched settlement; one idle interval is still safe.

Use one exclusive idle connection for claim/quarantine/executor and a separate heartbeat
connection. Run rejects overlapping use, joins each supervised claim and all cancellation before
return, and may restart only after that join. The parent may be a long-running cancellation
context; independent child deadlines bound each storage call and claim.

| Constructor option | Whole-millisecond bound |
| --- | --- |
| Grant |3..60000ms, compatible with lease supervision |
| IdleWait |1ms..1min |
| ErrorWait |1ms..1min, at least IdleWait |
| StorageTimeout |1ms..5s per reconciliation/claim call |
| ClaimTimeout |1ms..2min per supervised claim |

There are no hidden constructor defaults. Private process configuration/defaults are a separate
next task. JobPollFailureReporter is mandatory and must record locally without blocking or
network/DB I/O. It receives closed numeric phases1 quarantine/2 claim/3 execution and a redacted
cause wrapper; logging must never unwrap private provider or database details. Expected parent
cancellation is not an operational failure report. Reports do not mean a provider effect succeeded.

Synctest proves kind rotation, idle/error timing, storage and claim deadlines, parent cancellation/
cleanup join, malformed-claim rejection and exclusive Run/restart. It substitutes no real I/O.
A disposable compile overlay replacing error wait with idle wait produces4 runs where only1 is
allowed (RED0.004s); source remains unchanged after removing the overlay.

Native acceptance uses actual PostgreSQL/Ory/two-connection supervision: command insertion after
an observed real empty-claim return; durable429/Retry-After2 then one accepted Create; accepted
reply-loss expiry quarantine without replay; first provision, deactivation, second provision in
real serial attempt-time order; table-lock SQL timeout, stopped backend while lock remains,
reported failure/backoff and later successful command. SQL state is read from an independent
observer: statistics inside the lock-holding transaction are cached and cannot prove cancellation.

Run application race tests matching TestIdentityPoller and task test:integration:ory -- -race
-run TestIdentityPoller. Native test stop defers cancel/join before fixture or pool cleanup.
This is an in-process composition; least-privilege role, executable process lifecycle, actual
kill/restart and a separate identity worker resource report are verified below.

## Restricted database principal

All native polling fixtures now use a fresh restricted worker login and the exact reviewed
[column/function grants](worker-database-role.md), including actual positive/rejected operations.
Role provisioning stays outside startup. Private executable/startup validation and actual
process kill/restart are verified below.


## Private identity process

What: cmd/cms-worker composes the existing typed executor, outcome policy, lease runner and fair
poller. Why: the private runtime must own authority checks, cancellation and resources separately
from public HTTP/API delivery. No public listener or Ory Admin route is created.

Build with task build:worker inside the already-running cms-go Dev Container. Configure only the
[private worker keys](worker-database-role.md#private-configuration-contract), then run bin/cms-worker.
Do not reuse the API or migration environment. No role provisioning, migration or Docker startup
happens here. Production role/secret/network provisioning remains a separately authorized step.

Startup uses one shared configured deadline to open the two-connection pool, acquire both idle
connections and verify schema/effective authority on both. Only afterward is the private provider
client composed and polling started. worker.ready records the required schema version. Every
claim remains committed before provider work; separate heartbeat ownership and storage fences
are unchanged. The only implemented worker kinds are provision9/deactivate10, one active claim.

SIGTERM/interrupt cancels the parent context. The poller joins the supervised claim/provider/
heartbeat work before Run returns; acquired connections are released and the pool/provider
resources closed during return. worker.stopped is a joined-poller lifecycle observation;
actual process exit proves deferred resource closure. Cancellation of a dispatched effect never
fabricates failure/success: the marked running attempt remains for durable expiry reconciliation.

Failure reporting records only six fixed atomic counters (kind9/10, phase1/2/3). It never stores
or unwraps private error values, blocks the poller on a logger, or allocates per failure.
The process coordinator flushes numeric worker.poll_failures counts once per second and once
after poller join. Each flush swaps counters atomically; concurrent new failures remain for the
next interval. No per-job identifier, payload, email, provider body or arbitrary error text is
logged. Stderr is ordinary synchronous process output; operators must keep their log sink draining.

Task test:integration:ory builds the current worker binary before native tests, matching the
explicit Woodpecker build step. Tests start only owned native processes/temporary SQL fixtures.
Actual restricted provisioning, owner/API/malformed-config refusal and normal/active-I/O SIGTERM
are exercised. Active cancellation retains marked ownership without a terminal result; the
blocked Create never reaches Ory. Actual SIGKILL/restart recovery is verified below; a separate identity worker resource
report is measured under c3c2; the complete CMS and final API16MiB acceptance are not inferred.


## Actual process crash/restart evidence

What: native acceptance kills/reaps the production-linked worker at real HTTP boundaries and
restarts a fresh process with the same restricted role/database. Why: adapter failures, canceled
goroutines or injected exceptions cannot prove durable behavior across process loss.

Before dispatch, a proxy holds the first actual stable-command GET. The committed attempt is
running but unmarked; SIGKILL is verified from the reaped Unix wait status. A restarted worker
waits for actual database lease expiry, closes attempt1 FAILED/LEASE_EXPIRED and claims attempt2.
The proxy holds the new GET while tests verify fresh new ownership and reject the prior lease's
heartbeat, dispatch and success writes. The active second owner/head remains intact before and
after these probes. Releasing the proxy produces one real Ory Create/mapping/success; immutable
history has different owners, exact close/new-start time, and no dispatch on the expired head.

After dispatch, the proxy forwards the actual Create to native Ory, receives201 and withholds
the response until client disconnect. Tests SIGKILL/reap the worker and independently find the
accepted identity. Restart quarantines expired marked attempt1 OUTCOME_UNKNOWN/LEASE_EXPIRED
without another claim, another Create or invented CMS mapping. Job/head finish times agree and
follow lease expiry. The old lease remains unable to renew, dispatch or complete.

Both restarted processes stop cleanly by SIGTERM. The tests use a configured900ms lease to bound
elapsed time, not a fake clock or manually shortened database expiry. Other production defaults
are unchanged. Run task test:integration:ory -- -race -run '^TestIdentityWorkerCrash'.
The [identity worker resource report](../reports/p03-worker-resource.md) is measured separately;
the final complete CMS/API16MiB gate remains unverified.


## Private memory observation

SIGUSR1 on cms-worker requests worker.memory with aggregate Go counters only. A one-slot signal
channel coalesces bursts; shutdown unregisters, cancels and joins the observer. It starts before
runtime readiness and introduces no HTTP endpoint. Normal private process tests verify real
runtime counters plus the owned PID's Linux VmHWM/RSS and hold the shared job fixture lock.

Run task test:load:worker separately from API load. The resource-tagged test uses unchanged
worker defaults and actual SQL/Ory jobs, without runtime tuning or forced GC. The
[report and raw observations](../reports/p03-worker-resource.md) cover60 identity jobs and include
binary SHA, counts, elapsed time, five memory samples and limitations. Sampled heap/goroutines
are not continuous peaks. Worker future kinds and the complete API mix need their own evidence.

## Post autosave retention

Run `cms-worker retention` as a separate private process with the
[retention PostgreSQL role](worker-database-role.md#private-post-retention-role).
Use `CMS_WORKER_DATABASE_URL` or `CMS_WORKER_DATABASE_URL_FILE`, set
`CMS_ENV` explicitly, and use the same lease, startup and polling time
settings as the identity worker. The retention command rejects Ory Admin
settings and opens two connections, one for claim and pruning and one
for heartbeat. The default `cms-worker` command still runs identity jobs.

Readiness checks both connections before any claim. On SIGTERM, the process
cancels and joins active work. After an abrupt termination PostgreSQL releases
the blocked transaction, and a replacement process can reclaim the attempt
after the stored lease expires. The retained job attempts record the expired
and successful outcomes. Poll failures expose only numeric job kind, phase
and count. Run the native process tests with
`task test:integration:ory -- -race -run ^TestPostRetentionProcess`.

## Media verification process

Start the private media process with `cms-worker media`. Use the dedicated
media PostgreSQL role and normal CMS_WORKER database and lease settings.
Set CMS_WORKER_S3_ENDPOINT, CMS_WORKER_S3_REGION,
CMS_WORKER_S3_ACCESS_KEY_ID and CMS_WORKER_S3_SECRET_ACCESS_KEY. Set
CMS_WORKER_S3_UPLOAD_BUCKET for source objects and CMS_WORKER_S3_BLOB_BUCKET
for final objects. Production requires HTTPS. Give the worker read access
to accepted source objects and conditional PUT/HEAD access to final blobs.
The worker does not accept Ory credentials.

The process checks the schema and exact grants before polling. It uses a
second connection for heartbeat. Verified bytes are written to S3 before
PostgreSQL registration. A known invalid image settles as FAILED while
storage interruptions can be reclaimed after lease expiry within the
five-attempt budget.

Run `task test:integration:media-worker` in the Dev Container. The
restart test holds the blob row lock until the killed worker's lease
expires, since PostgreSQL may finish an in-flight statement after its
client dies. The restarted process must reuse the existing S3 version
and commit exactly one media registration.
