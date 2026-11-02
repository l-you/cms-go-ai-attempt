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

func TestJobDispatchCommitsMarkerExactlyOnce(t *testing.T) {
	t.Parallel()

	connection, jobID := committedIdentityJob(t)
	duration, err := jobs.NewLeaseDuration(30 * time.Second)
	require.NoError(t, err)
	lease, found, err := postgres.NewJobClaimer(connection).Claim(t.Context(), jobs.ProvisionIdentity, duration)
	require.NoError(t, err)
	require.True(t, found)

	manager := postgres.NewJobLeaseManager(connection)
	marked, err := manager.MarkDispatched(t.Context(), lease)
	require.NoError(t, err)
	require.True(t, marked)

	var state int16

	var dispatched time.Time

	err = localeConnection(t).QueryRow(t.Context(),
		"SELECT job.job_state, attempt.dispatched_at FROM jobs job "+
			"JOIN job_attempts attempt ON attempt.job_id = job.id AND attempt.attempt_number = job.attempt_count "+
			"WHERE job.id = $1", jobID).Scan(&state, &dispatched)
	require.NoError(t, err)
	assert.EqualValues(t, jobs.Running, state)
	assert.False(t, dispatched.Before(lease.Snapshot().GrantedAt))
	assert.False(t, dispatched.After(lease.Snapshot().ExpiresAt))
	marked, err = manager.MarkDispatched(t.Context(), lease)
	require.NoError(t, err)
	assert.False(t, marked)
}

func TestJobDispatchRejectsExpiredAndReclaimedOwner(t *testing.T) {
	t.Parallel()

	checkJobFenceExpired(t, func(manager *postgres.JobLeaseManager) jobFenceOperation {
		return manager.MarkDispatched
	})
}

func TestJobDispatchConcurrentCallsGrantOnce(t *testing.T) {
	t.Parallel()

	checkJobFenceContention(t, func(manager *postgres.JobLeaseManager) jobFenceOperation {
		return manager.MarkDispatched
	})
}

func TestJobDispatchRequiresExactFencingFacts(t *testing.T) {
	t.Parallel()

	checkJobFenceTokens(t, func(manager *postgres.JobLeaseManager) jobFenceOperation {
		return manager.MarkDispatched
	})
}

func TestJobDispatchPreventsExpiredReplay(t *testing.T) {
	t.Parallel()

	connection, _ := committedIdentityJob(t)
	duration, err := jobs.NewLeaseDuration(100 * time.Millisecond)
	require.NoError(t, err)

	claimer := postgres.NewJobClaimer(connection)
	lease, found, err := claimer.Claim(t.Context(), jobs.ProvisionIdentity, duration)
	require.NoError(t, err)
	require.True(t, found)

	marked, err := postgres.NewJobLeaseManager(connection).MarkDispatched(t.Context(), lease)
	require.NoError(t, err)
	require.True(t, marked)
	waitJobLeaseExpiry(t, connection, lease)
	_, found, err = claimer.Claim(t.Context(), jobs.ProvisionIdentity, duration)
	require.NoError(t, err)
	assert.False(t, found, "committed dispatch must exclude automatic replay")
}
