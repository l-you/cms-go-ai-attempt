//go:build integration

package ory_test

import (
	"context"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/ory/admin"
	"github.com/RevoTale/cms-go/internal/adapters/postgres"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/jobs"
)

func TestIdentityOutcomeNativeSuccessSurvivesRenewal(t *testing.T) {
	t.Parallel()

	fixture := startOryFixture(t)
	work := fixture.provisionWorkFor(t, 900*time.Millisecond)
	runner := supervisedIdentityOutcome(t, delayedIdentityOrigin(t, fixture.adminURL))

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	require.NoError(t, runner.Run(ctx, work.lease))
	assertNativeLeaseResult(t, fixture, work)
}

func TestIdentityOutcomeNativeRejectionIsDurablyFailed(t *testing.T) {
	t.Parallel()

	fixture := startOryFixture(t)
	work := fixture.provisionWorkFor(t, 900*time.Millisecond)
	origin, calls := nativeAdmissionOrigin(t, fixture.adminURL, http.StatusBadRequest)
	runner := supervisedIdentityOutcome(t, origin)

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	require.NoError(t, runner.Run(ctx, work.lease))
	assert.EqualValues(t, 1, calls.attempts.Load())
	assert.Zero(t, calls.forwarded.Load())

	directory := directNativeOutcomeDirectory(t, fixture)
	_, found, err := directory.Find(ctx, work.input.CommandID, work.input.Email)
	require.NoError(t, err)
	assert.False(t, found)

	var failed bool

	err = fixture.database.admin.QueryRow(t.Context(),
		"SELECT job.job_state = 4 AND job.error_class = 2 AND job.lease_owner IS NULL "+
			"AND attempt.outcome = 4 AND attempt.error_class = 2 AND attempt.dispatched_at IS NOT NULL "+
			"AND attempt.finished_at = job.finished_at AND attempt.retry_at IS NULL "+
			"AND NOT EXISTS (SELECT 1 FROM cms_users WHERE email = $2) "+
			"FROM jobs job JOIN job_attempts attempt ON attempt.job_id = job.id WHERE job.id = $1",
		work.lease.Snapshot().JobID.String(), work.input.Email.String()).Scan(&failed)
	require.NoError(t, err)
	assert.True(t, failed)
	assertNativeOutcomeNotClaimable(t, work)
}

func TestIdentityOutcomeNativeUncertaintyIsDurablyUnknown(t *testing.T) {
	t.Parallel()

	fixture := startOryFixture(t)
	work := fixture.provisionWorkFor(t, 900*time.Millisecond)
	origin, calls := nativeReplyLossOrigin(t, fixture.adminURL, false)
	runner := supervisedIdentityOutcome(t, origin)

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	require.NoError(t, runner.Run(ctx, work.lease))
	assert.EqualValues(t, 1, calls.creates.Load())
	assert.EqualValues(t, 2, calls.finds.Load())
	assert.EqualValues(t, 2, calls.dropped.Load())
	assertNativeReplyLossResult(t, fixture, work, false)
}

func TestIdentityOutcomeNativeRetrySettlesClaimThenRunsFreshAttempt(t *testing.T) {
	t.Parallel()

	fixture := startOryFixture(t)
	work := fixture.provisionWorkFor(t, 900*time.Millisecond)
	origin, calls := nativeRateLimitedOrigin(t, fixture.adminURL)
	runner := supervisedIdentityOutcome(t, origin)

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	require.NoError(t, runner.Run(ctx, work.lease))
	assert.EqualValues(t, 1, calls.attempts.Load())
	assert.Zero(t, calls.forwarded.Load())

	var queued bool

	err := fixture.database.admin.QueryRow(t.Context(),
		"SELECT job.job_state = 1 AND job.lease_owner IS NULL AND job.finished_at IS NULL "+
			"AND job.attempt_count = 1 AND attempt.outcome = 4 AND attempt.error_class = 4 "+
			"AND attempt.retry_minimum_ms = 2000 AND attempt.retry_at = job.next_run_at "+
			"FROM jobs job JOIN job_attempts attempt ON attempt.job_id = job.id WHERE job.id = $1",
		work.lease.Snapshot().JobID.String()).Scan(&queued)
	require.NoError(t, err)
	require.True(t, queued, "nil means this claim is durably settled, not that provider creation succeeded")
	assertNativeOutcomeNotClaimable(t, work)

	directory := directNativeOutcomeDirectory(t, fixture)
	_, found, err := directory.Find(ctx, work.input.CommandID, work.input.Email)
	require.NoError(t, err)
	require.False(t, found)
	waitNativeRetryReady(t, fixture, work)
	runNextNativeRetry(ctx, t, runner, work)
	assert.EqualValues(t, 2, calls.attempts.Load())
	assert.EqualValues(t, 1, calls.forwarded.Load())
	assertNativeRetryResult(t, fixture, work, directory)
}

func supervisedIdentityOutcome(t *testing.T, origin string) *application.LeaseRunner {
	t.Helper()

	pool, err := postgres.OpenWorker(t.Context(), os.Getenv("CMS_TEST_DATABASE_URL"), 2)
	require.NoError(t, err)
	t.Cleanup(pool.Close)
	worker, err := pool.Acquire(t.Context())
	require.NoError(t, err)
	t.Cleanup(worker.Release)
	heartbeat, err := pool.Acquire(t.Context())
	require.NoError(t, err)
	t.Cleanup(heartbeat.Release)

	manager := postgres.NewJobLeaseManager(worker.Conn())
	outcome, err := application.NewIdentityOutcomeExecutor(application.IdentityOutcomeExecutorOptions{
		Executor: identityExecutor(t, worker.Conn(), origin), Failures: manager, Unverified: manager, Retries: manager,
	})
	require.NoError(t, err)
	grant, err := jobs.NewLeaseDuration(900 * time.Millisecond)
	require.NoError(t, err)
	runner, err := application.NewLeaseRunner(outcome, postgres.NewJobLeaseManager(heartbeat.Conn()), grant)
	require.NoError(t, err)

	return runner
}

func directNativeOutcomeDirectory(t *testing.T, fixture *oryFixture) *admin.Directory {
	t.Helper()

	directory, err := admin.NewDirectory(fixture.adminURL, time.Second)
	require.NoError(t, err)
	t.Cleanup(directory.CloseIdleConnections)

	return directory
}

func assertNativeOutcomeNotClaimable(t *testing.T, work nativeIdentityWork) {
	t.Helper()

	grant, err := jobs.NewLeaseDuration(900 * time.Millisecond)
	require.NoError(t, err)
	_, found, err := postgres.NewJobClaimer(work.connection).Claim(t.Context(), jobs.ProvisionIdentity, grant)
	require.NoError(t, err)
	assert.False(t, found, "settled failure or delayed retry must not dispatch another effect now")
}

func runNextNativeRetry(
	ctx context.Context, t *testing.T, runner *application.LeaseRunner, work nativeIdentityWork,
) {
	t.Helper()

	grant, err := jobs.NewLeaseDuration(900 * time.Millisecond)
	require.NoError(t, err)
	next, found, err := postgres.NewJobClaimer(work.connection).Claim(ctx, jobs.ProvisionIdentity, grant)
	require.NoError(t, err)
	require.True(t, found)
	assert.EqualValues(t, 2, next.Snapshot().Attempt)
	assert.NotEqual(t, work.lease.Snapshot().OwnerID, next.Snapshot().OwnerID)
	require.NoError(t, runner.Run(ctx, next))
}
