//go:build integration

package postgres_test

import (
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

	checkJobFenceExpired(t, func(manager *postgres.JobLeaseManager) jobFenceOperation {
		return manager.Succeed
	})
}

func TestJobCompletionConcurrentCallsSucceedOnce(t *testing.T) {
	t.Parallel()

	checkJobFenceContention(t, func(manager *postgres.JobLeaseManager) jobFenceOperation {
		return manager.Succeed
	})
}

func TestJobCompletionRequiresExactFencingFacts(t *testing.T) {
	t.Parallel()

	checkJobFenceTokens(t, func(manager *postgres.JobLeaseManager) jobFenceOperation {
		return manager.Succeed
	})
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
