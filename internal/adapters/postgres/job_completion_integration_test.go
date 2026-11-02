//go:build integration

package postgres_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres"
	"github.com/RevoTale/cms-go/internal/core/jobs"
)

func TestJobCompletionCommitsOnceWithRetainedAttempt(t *testing.T) {
	t.Parallel()

	connection, jobID := committedIdentityJob(t)
	duration, err := jobs.NewLeaseDuration(30 * time.Second)
	require.NoError(t, err)
	lease, found, err := postgres.NewJobClaimer(connection).Claim(t.Context(), jobs.ProvisionIdentity, duration)
	require.NoError(t, err)
	require.True(t, found)

	manager := postgres.NewJobLeaseManager(connection)
	completed, err := manager.Succeed(t.Context(), lease)
	require.NoError(t, err)
	require.True(t, completed)

	var state, outcome int16

	var finished, attemptFinished time.Time

	var cleared bool

	err = localeConnection(t).QueryRow(t.Context(),
		"SELECT job.job_state, attempt.outcome, job.finished_at, attempt.finished_at, "+
			"(job.lease_owner IS NULL AND job.lease_expires_at IS NULL) FROM jobs job "+
			"JOIN job_attempts attempt ON attempt.job_id = job.id AND attempt.attempt_number = job.attempt_count "+
			"WHERE job.id = $1", jobID).Scan(&state, &outcome, &finished, &attemptFinished, &cleared)
	require.NoError(t, err)
	assert.EqualValues(t, jobs.Succeeded, state)
	assert.EqualValues(t, jobs.Succeeded, outcome)
	assert.True(t, finished.Equal(attemptFinished))
	assert.True(t, cleared)
	assert.False(t, finished.After(lease.Snapshot().ExpiresAt))
	completed, err = manager.Succeed(t.Context(), lease)
	require.NoError(t, err)
	assert.False(t, completed)
	_, found, err = manager.Heartbeat(t.Context(), lease, duration)
	require.NoError(t, err)
	assert.False(t, found)
}

func TestJobCompletionRejectsExpiredAndReclaimedOwner(t *testing.T) {
	t.Parallel()

	connection, _ := committedIdentityJob(t)
	short, err := jobs.NewLeaseDuration(30 * time.Millisecond)
	require.NoError(t, err)

	claimer := postgres.NewJobClaimer(connection)
	first, found, err := claimer.Claim(t.Context(), jobs.ProvisionIdentity, short)
	require.NoError(t, err)
	require.True(t, found)
	waitJobLeaseExpiry(t, connection, first)

	manager := postgres.NewJobLeaseManager(connection)
	completed, err := manager.Succeed(t.Context(), first)
	require.NoError(t, err)
	assert.False(t, completed)

	duration, err := jobs.NewLeaseDuration(30 * time.Second)
	require.NoError(t, err)
	second, found, err := claimer.Claim(t.Context(), jobs.ProvisionIdentity, duration)
	require.NoError(t, err)
	require.True(t, found)
	completed, err = manager.Succeed(t.Context(), first)
	require.NoError(t, err)
	assert.False(t, completed)
	completed, err = manager.Succeed(t.Context(), second)
	require.NoError(t, err)
	assert.True(t, completed)
}

func TestJobCompletionConcurrentCallsSucceedOnce(t *testing.T) {
	t.Parallel()

	connection, _ := committedIdentityJob(t)
	duration, err := jobs.NewLeaseDuration(30 * time.Second)
	require.NoError(t, err)
	lease, found, err := postgres.NewJobClaimer(connection).Claim(t.Context(), jobs.ProvisionIdentity, duration)
	require.NoError(t, err)
	require.True(t, found)

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	results := make(chan jobCompletionResult, 20)
	start := make(chan struct{})

	var workers sync.WaitGroup

	for range cap(results) {
		manager := postgres.NewJobLeaseManager(localeConnection(t))

		workers.Go(func() {
			<-start

			succeeded, completionErr := manager.Succeed(ctx, lease)
			results <- jobCompletionResult{succeeded: succeeded, err: completionErr}
		})
	}

	close(start)
	workers.Wait()
	close(results)

	successes := 0

	for result := range results {
		require.NoError(t, result.err)

		if result.succeeded {
			successes++
		}
	}

	assert.Equal(t, 1, successes)
}

func TestJobCompletionRequiresExactFencingFacts(t *testing.T) {
	t.Parallel()

	connection, _ := committedIdentityJob(t)
	duration, err := jobs.NewLeaseDuration(30 * time.Second)
	require.NoError(t, err)
	lease, found, err := postgres.NewJobClaimer(connection).Claim(t.Context(), jobs.ProvisionIdentity, duration)
	require.NoError(t, err)
	require.True(t, found)

	manager := postgres.NewJobLeaseManager(connection)

	for _, alter := range []func(*jobs.LeaseSnapshot){
		func(value *jobs.LeaseSnapshot) { value.OwnerID = value.JobID },
		func(value *jobs.LeaseSnapshot) { value.JobID = value.OwnerID },
		func(value *jobs.LeaseSnapshot) { value.Attempt++ },
		func(value *jobs.LeaseSnapshot) { value.Kind = jobs.DeactivateIdentity },
	} {
		snapshot := lease.Snapshot()
		alter(&snapshot)
		other, createErr := jobs.NewLease(snapshot)
		require.NoError(t, createErr)
		completed, completionErr := manager.Succeed(t.Context(), other)
		require.NoError(t, completionErr)
		assert.False(t, completed)
	}

	completed, err := manager.Succeed(t.Context(), lease)
	require.NoError(t, err)
	assert.True(t, completed)
}

func TestJobCompletionRetainsRecordedDispatch(t *testing.T) {
	t.Parallel()

	connection, jobID := committedIdentityJob(t)
	duration, err := jobs.NewLeaseDuration(30 * time.Second)
	require.NoError(t, err)
	lease, found, err := postgres.NewJobClaimer(connection).Claim(t.Context(), jobs.ProvisionIdentity, duration)
	require.NoError(t, err)
	require.True(t, found)

	_, err = connection.Exec(t.Context(),
		"UPDATE job_attempts SET dispatched_at = clock_timestamp() WHERE job_id = $1", jobID)
	require.NoError(t, err)
	completed, err := postgres.NewJobLeaseManager(connection).Succeed(t.Context(), lease)
	require.NoError(t, err)
	assert.True(t, completed)

	var dispatched bool

	err = connection.QueryRow(t.Context(),
		"SELECT dispatched_at IS NOT NULL FROM job_attempts WHERE job_id = $1", jobID).Scan(&dispatched)
	require.NoError(t, err)
	assert.True(t, dispatched)
}
