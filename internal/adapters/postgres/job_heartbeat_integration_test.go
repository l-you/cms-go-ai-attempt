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

func TestJobHeartbeatCommitsMatchingAttemptWithoutShortening(t *testing.T) {
	t.Parallel()

	connection, jobID := committedIdentityJob(t)
	short, err := jobs.NewLeaseDuration(200 * time.Millisecond)
	require.NoError(t, err)
	first, found, err := postgres.NewJobClaimer(connection).Claim(t.Context(), jobs.ProvisionIdentity, short)
	require.NoError(t, err)
	require.True(t, found)

	duration, err := jobs.NewLeaseDuration(time.Minute)
	require.NoError(t, err)

	manager := postgres.NewJobLeaseManager(connection)
	renewed, found, err := manager.Heartbeat(t.Context(), first, duration)
	require.NoError(t, err)
	require.True(t, found)
	assert.Equal(t, first.Snapshot().OwnerID, renewed.Snapshot().OwnerID)
	assert.Equal(t, first.Snapshot().Attempt, renewed.Snapshot().Attempt)
	assert.True(t, renewed.Snapshot().ExpiresAt.After(first.Snapshot().ExpiresAt))
	assert.Equal(t, time.Minute, renewed.Snapshot().ExpiresAt.Sub(renewed.Snapshot().GrantedAt))

	var jobExpiry, attemptExpiry time.Time

	var count int

	observer := localeConnection(t)
	err = observer.QueryRow(t.Context(),
		"SELECT job.lease_expires_at, attempt.lease_expires_at, job.attempt_count FROM jobs job "+
			"JOIN job_attempts attempt ON attempt.job_id = job.id AND attempt.attempt_number = job.attempt_count "+
			"WHERE job.id = $1", jobID).Scan(&jobExpiry, &attemptExpiry, &count)
	require.NoError(t, err)
	assert.True(t, renewed.Snapshot().ExpiresAt.Equal(jobExpiry))
	assert.True(t, jobExpiry.Equal(attemptExpiry))
	assert.Equal(t, 1, count)

	unchanged, found, err := manager.Heartbeat(t.Context(), first, short)
	require.NoError(t, err)
	require.True(t, found)
	assert.Equal(t, renewed.Snapshot(), unchanged.Snapshot())
}

func TestJobHeartbeatRejectsExpiredAndReclaimedOwner(t *testing.T) {
	t.Parallel()

	connection, _ := committedIdentityJob(t)
	short, err := jobs.NewLeaseDuration(30 * time.Millisecond)
	require.NoError(t, err)

	claimer := postgres.NewJobClaimer(connection)
	first, found, err := claimer.Claim(t.Context(), jobs.ProvisionIdentity, short)
	require.NoError(t, err)
	require.True(t, found)
	waitJobLeaseExpiry(t, connection, first)

	duration, err := jobs.NewLeaseDuration(30 * time.Second)
	require.NoError(t, err)

	manager := postgres.NewJobLeaseManager(connection)
	_, found, err = manager.Heartbeat(t.Context(), first, duration)
	require.NoError(t, err)
	assert.False(t, found)

	second, found, err := claimer.Claim(t.Context(), jobs.ProvisionIdentity, duration)
	require.NoError(t, err)
	require.True(t, found)
	_, found, err = manager.Heartbeat(t.Context(), first, duration)
	require.NoError(t, err)
	assert.False(t, found)
	_, found, err = manager.Heartbeat(t.Context(), second, duration)
	require.NoError(t, err)
	assert.True(t, found)
}

func TestJobHeartbeatRequiresExactFencingFacts(t *testing.T) {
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
		_, found, heartbeatErr := manager.Heartbeat(t.Context(), other, duration)
		require.NoError(t, heartbeatErr)
		assert.False(t, found)
	}

	_, found, err = manager.Heartbeat(t.Context(), lease, duration)
	require.NoError(t, err)
	assert.True(t, found)
}
