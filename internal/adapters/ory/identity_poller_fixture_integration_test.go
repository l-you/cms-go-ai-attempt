//go:build integration

package ory_test

import (
	"context"
	"crypto/rand"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/identity"
	"github.com/RevoTale/cms-go/internal/core/jobs"
)

type nativePollFailureReporter struct{ count atomic.Int32 }

func (reporter *nativePollFailureReporter) ReportFailure(_ jobs.Kind, _ application.JobPollPhase, _ error) {
	reporter.count.Add(1)
}

type nativePollFixture struct {
	idle     <-chan struct{}
	poller   *application.IdentityPoller
	pid      uint32
	failures nativePollFailureReporter
}

type queuedPollIdentity struct {
	id    string
	input jobs.ProvisionIdentityInput
}

func nativePoller(t *testing.T, origin string) *nativePollFixture {
	t.Helper()

	return nativePollerWithBackoff(t, origin, 40*time.Millisecond)
}

func nativePollerWithBackoff(t *testing.T, origin string, backoff time.Duration) *nativePollFixture {
	t.Helper()

	pool, err := postgres.OpenWorker(t.Context(), privateWorkerFixtureURL(t), 2)
	require.NoError(t, err)
	t.Cleanup(pool.Close)
	worker, err := pool.Acquire(t.Context())
	require.NoError(t, err)
	t.Cleanup(worker.Release)
	heartbeat, err := pool.Acquire(t.Context())
	require.NoError(t, err)
	t.Cleanup(heartbeat.Release)

	require.NoError(t, postgres.NewIdentityWorkerReadiness(worker.Conn()).Ready(t.Context()))

	manager := postgres.NewJobLeaseManager(worker.Conn())
	executor, err := application.NewIdentityOutcomeExecutor(application.IdentityOutcomeExecutorOptions{
		Executor: identityExecutor(t, worker.Conn(), origin), Failures: manager, Unverified: manager, Retries: manager,
	})
	require.NoError(t, err)
	grant, err := jobs.NewLeaseDuration(900 * time.Millisecond)
	require.NoError(t, err)
	runner, err := application.NewLeaseRunner(executor, postgres.NewJobLeaseManager(heartbeat.Conn()), grant)
	require.NoError(t, err)

	var fixture nativePollFixture

	fixture.pid = worker.Conn().PgConn().PID()
	emptyClaim := make(chan struct{})
	fixture.idle = emptyClaim
	claimer := &nativeObservedPollClaimer{
		delegate: postgres.NewJobClaimer(worker.Conn()), idle: emptyClaim, once: sync.Once{},
	}
	fixture.poller, err = application.NewIdentityPoller(application.IdentityPollerOptions{
		Claimer: claimer, Expiry: manager, Runner: runner,
		Reporter: &fixture.failures, Grant: grant, IdleWait: 20 * time.Millisecond, ErrorWait: backoff,
		StorageTimeout: time.Second, ClaimTimeout: 5 * time.Second,
	})
	require.NoError(t, err)

	return &fixture
}

func queuePollProvision(t *testing.T, fixture *oryFixture) queuedPollIdentity {
	t.Helper()

	var jobID, commandUUID string

	err := fixture.database.admin.QueryRow(t.Context(), "SELECT uuidv7()::text, uuidv7()::text").Scan(&jobID, &commandUUID)
	require.NoError(t, err)

	email := strings.ToLower(rand.Text()) + "@example.test"
	cleanupNativeIdentityWork(t, jobID, email)
	_, err = fixture.database.admin.Exec(t.Context(),
		"INSERT INTO jobs (id, job_kind, semantic_key, payload) VALUES ($1, 9, $2, "+
			"jsonb_build_object('commandId', $3::text, 'email', $2::text, 'role', 2))", jobID, email, commandUUID)
	require.NoError(t, err)
	commandID, err := identifier.Parse(commandUUID)
	require.NoError(t, err)
	mailbox, err := identity.ParseEmail(email)
	require.NoError(t, err)

	return queuedPollIdentity{id: jobID, input: jobs.ProvisionIdentityInput{
		CommandID: commandID, Email: mailbox, Role: identity.Editor,
	}}
}

func stopNativePoller(t *testing.T, cancel context.CancelFunc, completed <-chan error) {
	t.Helper()

	cancel()

	select {
	case err := <-completed:
		require.ErrorIs(t, err, context.Canceled)
	case <-time.After(fixtureCleanupTimeout):
		t.Fatal("native poller did not join before fixture cleanup")
	}
}

func waitPollState(t *testing.T, fixture *oryFixture, jobID string, expected jobs.State) {
	t.Helper()

	require.Eventually(t, func() bool {
		var state int16

		err := fixture.database.admin.QueryRow(t.Context(), "SELECT job_state FROM jobs WHERE id = $1", jobID).Scan(&state)

		return err == nil && state == int16(expected)
	}, fixtureCleanupTimeout, fixturePollInterval)
}

func assertPollProvisioned(t *testing.T, fixture *oryFixture, work queuedPollIdentity, attempts int32) {
	t.Helper()

	remote, found, err := directNativeOutcomeDirectory(t, fixture).Find(
		t.Context(), work.input.CommandID, work.input.Email)
	require.NoError(t, err)
	require.True(t, found)
	user, found, err := postgres.NewUserReader(fixture.database.admin).Find(t.Context(), remote)
	require.NoError(t, err)
	require.True(t, found)
	assert.Equal(t, work.input.Email, user.Email())
	assert.Equal(t, work.input.Role, user.Role())
	assert.True(t, user.Active())

	var committed bool

	err = fixture.database.admin.QueryRow(t.Context(),
		"SELECT job.job_state = 3 AND job.attempt_count = $2 AND attempt.outcome = 3 "+
			"AND attempt.finished_at = job.finished_at AND job.lease_owner IS NULL "+
			"AND (SELECT count(*) FROM job_attempts WHERE job_id = job.id) = $2 "+
			"FROM jobs job JOIN job_attempts attempt ON attempt.job_id = job.id "+
			"AND attempt.attempt_number = job.attempt_count WHERE job.id = $1",
		work.id, attempts).Scan(&committed)
	require.NoError(t, err)
	assert.True(t, committed)
}

func queuePollDeactivation(t *testing.T, fixture *oryFixture, target string) string {
	t.Helper()

	var jobID string

	require.NoError(t, fixture.database.admin.QueryRow(t.Context(), "SELECT uuidv7()::text").Scan(&jobID))
	cleanupNativeIdentityWork(t, jobID, "")
	_, err := fixture.database.admin.Exec(t.Context(),
		"INSERT INTO jobs (id, job_kind, semantic_key, payload) VALUES ($1, 10, $2, "+
			"jsonb_build_object('identityId', $2::text))", jobID, target)
	require.NoError(t, err)

	return jobID
}

type nativeObservedPollClaimer struct {
	delegate *postgres.JobClaimer
	idle     chan struct{}
	once     sync.Once
}

func (claimer *nativeObservedPollClaimer) Claim(
	ctx context.Context, kind jobs.Kind, duration jobs.LeaseDuration,
) (jobs.Lease, bool, error) {
	lease, found, err := claimer.delegate.Claim(ctx, kind, duration)
	if err != nil {
		return lease, false, fmt.Errorf("observe native claim: %w", err)
	}

	if !found {
		claimer.once.Do(func() { close(claimer.idle) })
	}

	return lease, found, nil
}
