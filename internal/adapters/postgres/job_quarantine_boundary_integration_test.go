//go:build integration

package postgres_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres"
	"github.com/RevoTale/cms-go/internal/core/jobs"
)

func TestJobQuarantineExcludesFreshUnmarkedAndOtherKinds(t *testing.T) {
	t.Parallel()

	for _, marked := range []bool{false, true} {
		t.Run(map[bool]string{false: "expired unmarked", true: "fresh marked"}[marked], func(t *testing.T) {
			t.Parallel()

			grant := 100 * time.Millisecond
			if marked {
				grant = 30 * time.Second
			}

			connection, lease := quarantineLease(t, marked, grant)
			if !marked {
				waitJobLeaseExpiry(t, connection, lease)
			}

			applied, err := postgres.NewJobLeaseManager(connection).QuarantineExpired(t.Context(), jobs.ProvisionIdentity)
			require.NoError(t, err)
			assert.False(t, applied)

			var running bool

			err = connection.QueryRow(t.Context(), "SELECT job_state = 2 FROM jobs WHERE id = $1",
				lease.Snapshot().JobID.String()).Scan(&running)
			require.NoError(t, err)
			assert.True(t, running)
		})
	}
}

func TestJobQuarantineRequiresIdleConnectionKindAndActiveContext(t *testing.T) {
	t.Parallel()

	connection, lease := quarantineLease(t, true, 100*time.Millisecond)
	waitJobLeaseExpiry(t, connection, lease)

	manager := postgres.NewJobLeaseManager(connection)
	for _, kind := range []jobs.Kind{0, 12} {
		applied, err := manager.QuarantineExpired(t.Context(), kind)
		require.Error(t, err)
		assert.False(t, applied)
	}

	applied, err := postgres.NewJobLeaseManager(nil).QuarantineExpired(t.Context(), jobs.ProvisionIdentity)
	require.Error(t, err)
	assert.False(t, applied)
	applied, err = manager.QuarantineExpired(t.Context(), jobs.DeactivateIdentity)
	require.NoError(t, err)
	assert.False(t, applied)

	transaction, err := connection.Begin(t.Context())
	require.NoError(t, err)
	cleanupIdentityApplyTransaction(t, transaction)
	applied, err = manager.QuarantineExpired(t.Context(), jobs.ProvisionIdentity)
	require.Error(t, err)
	assert.False(t, applied)
	require.NoError(t, transaction.Rollback(t.Context()))

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	applied, err = manager.QuarantineExpired(ctx, jobs.ProvisionIdentity)
	require.ErrorIs(t, err, context.Canceled)
	assert.False(t, applied)
	applied, err = manager.QuarantineExpired(t.Context(), jobs.ProvisionIdentity)
	require.NoError(t, err)
	assert.True(t, applied)
}

func TestJobQuarantineSkipsLockedJobsAndPreservesCommittedRenewal(t *testing.T) {
	t.Parallel()

	connection, lease := quarantineLease(t, true, 500*time.Millisecond)
	commit := holdJobHeartbeat(t, lease)
	waitJobLeaseExpiry(t, connection, lease)

	ctx, cancel := context.WithTimeout(t.Context(), 250*time.Millisecond)
	defer cancel()

	applied, err := postgres.NewJobLeaseManager(localeConnection(t)).QuarantineExpired(ctx, jobs.ProvisionIdentity)
	require.NoError(t, err)
	assert.False(t, applied, "a held job must be skipped without waiting for its lock")
	require.NoError(t, commit(t.Context()))
	applied, err = postgres.NewJobLeaseManager(connection).QuarantineExpired(t.Context(), jobs.ProvisionIdentity)
	require.NoError(t, err)
	assert.False(t, applied, "committed fresh renewal must remain authoritative")

	var renewed bool

	err = connection.QueryRow(t.Context(),
		"SELECT job.job_state = 2 AND job.lease_expires_at > clock_timestamp() "+
			"AND attempt.outcome IS NULL AND attempt.lease_expires_at = job.lease_expires_at "+
			"FROM jobs job JOIN job_attempts attempt ON attempt.job_id = job.id WHERE job.id = $1",
		lease.Snapshot().JobID.String()).Scan(&renewed)
	require.NoError(t, err)
	assert.True(t, renewed)
}
