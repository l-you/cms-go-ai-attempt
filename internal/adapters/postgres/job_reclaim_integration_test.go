//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres"
	"github.com/RevoTale/cms-go/internal/core/jobs"
)

func TestJobReclaimRetainsExpiredUndispatchedAttempt(t *testing.T) {
	t.Parallel()

	connection, jobID := committedIdentityJob(t)
	short, err := jobs.NewLeaseDuration(30 * time.Millisecond)
	require.NoError(t, err)

	claimer := postgres.NewJobClaimer(connection)
	first, found, err := claimer.Claim(t.Context(), jobs.ProvisionIdentity, short)
	require.NoError(t, err)
	require.True(t, found)
	waitJobLeaseExpiry(t, connection, first)

	duration, err := jobs.NewLeaseDuration(30 * time.Second)
	require.NoError(t, err)
	second, found, err := claimer.Claim(t.Context(), jobs.ProvisionIdentity, duration)
	require.NoError(t, err)
	require.True(t, found, "expired undispatched work must be reclaimable")
	assert.Equal(t, jobID, second.Snapshot().JobID.String())
	assert.EqualValues(t, 2, second.Snapshot().Attempt)
	assert.NotEqual(t, first.Snapshot().OwnerID, second.Snapshot().OwnerID)

	var outcome, class int16

	err = connection.QueryRow(t.Context(),
		"SELECT outcome, error_class FROM job_attempts WHERE job_id = $1 AND attempt_number = 1",
		jobID).Scan(&outcome, &class)
	require.NoError(t, err)
	assert.EqualValues(t, jobs.Failed, outcome)
	assert.EqualValues(t, jobs.LeaseExpired, class)
}

func TestJobReclaimNeverRepeatsDispatchedAttempt(t *testing.T) {
	t.Parallel()

	connection, jobID := committedIdentityJob(t)
	duration, err := jobs.NewLeaseDuration(100 * time.Millisecond)
	require.NoError(t, err)

	claimer := postgres.NewJobClaimer(connection)
	first, found, err := claimer.Claim(t.Context(), jobs.ProvisionIdentity, duration)
	require.NoError(t, err)
	require.True(t, found)
	_, err = connection.Exec(t.Context(),
		"UPDATE job_attempts SET dispatched_at = clock_timestamp() WHERE job_id = $1", jobID)
	require.NoError(t, err)
	waitJobLeaseExpiry(t, connection, first)
	_, found, err = claimer.Claim(t.Context(), jobs.ProvisionIdentity, duration)
	require.NoError(t, err)
	assert.False(t, found)

	var attempts int

	err = connection.QueryRow(t.Context(), "SELECT count(*) FROM job_attempts WHERE job_id = $1", jobID).Scan(&attempts)
	require.NoError(t, err)
	assert.Equal(t, 1, attempts)
}

func waitJobLeaseExpiry(t *testing.T, connection *pgx.Conn, lease jobs.Lease) {
	t.Helper()

	require.Eventually(t, func() bool {
		var expired bool

		err := connection.QueryRow(t.Context(), "SELECT clock_timestamp() >= $1::timestamptz",
			lease.Snapshot().ExpiresAt).Scan(&expired)
		require.NoError(t, err)

		return expired
	}, 2*time.Second, 5*time.Millisecond)
}

func TestJobReclaimConcurrentWorkersKeepOneReplacement(t *testing.T) {
	t.Parallel()

	connection, jobID := committedIdentityJob(t)
	short, err := jobs.NewLeaseDuration(30 * time.Millisecond)
	require.NoError(t, err)
	first, found, err := postgres.NewJobClaimer(connection).Claim(t.Context(), jobs.ProvisionIdentity, short)
	require.NoError(t, err)
	require.True(t, found)
	waitJobLeaseExpiry(t, connection, first)

	duration, err := jobs.NewLeaseDuration(30 * time.Second)
	require.NoError(t, err)
	results := claimJobWave(t, duration)
	winners := 0

	for _, outcome := range results {
		require.NoError(t, outcome.err)

		if outcome.found {
			winners++

			assert.Equal(t, jobID, outcome.lease.Snapshot().JobID.String())
			assert.EqualValues(t, 2, outcome.lease.Snapshot().Attempt)
			assert.NotEqual(t, first.Snapshot().OwnerID, outcome.lease.Snapshot().OwnerID)
		}
	}

	assert.Equal(t, 1, winners)

	var attempts int

	err = connection.QueryRow(t.Context(), "SELECT count(*) FROM job_attempts WHERE job_id = $1", jobID).Scan(&attempts)
	require.NoError(t, err)
	assert.Equal(t, 2, attempts)
}

func TestJobReclaimRechecksConcurrentDispatchMarker(t *testing.T) {
	t.Parallel()

	connection, jobID := committedIdentityJob(t)
	short, err := jobs.NewLeaseDuration(30 * time.Millisecond)
	require.NoError(t, err)
	first, found, err := postgres.NewJobClaimer(connection).Claim(t.Context(), jobs.ProvisionIdentity, short)
	require.NoError(t, err)
	require.True(t, found)
	waitJobLeaseExpiry(t, connection, first)
	marker, err := localeConnection(t).Begin(t.Context())
	require.NoError(t, err)
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(t.Context()), time.Second)
		defer cancel()

		rollbackErr := marker.Rollback(ctx)
		if !errors.Is(rollbackErr, pgx.ErrTxClosed) {
			assert.NoError(t, rollbackErr)
		}
	})
	// Deliberately model a writer outside the future job-first dispatch protocol.
	_, err = marker.Exec(t.Context(),
		"UPDATE job_attempts SET dispatched_at = clock_timestamp() WHERE job_id = $1", jobID)
	require.NoError(t, err)

	worker := localeConnection(t)
	pid := int64(worker.PgConn().PID())

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	completed := make(chan jobClaimResult, 1)

	go func() {
		lease, found, err := postgres.NewJobClaimer(worker).Claim(ctx, jobs.ProvisionIdentity, short)
		completed <- jobClaimResult{lease: lease, found: found, err: err}
	}()

	require.Eventually(t, func() bool {
		var blocked bool

		err := connection.QueryRow(t.Context(),
			"SELECT wait_event_type = 'Lock' FROM pg_stat_activity WHERE pid::bigint = $1", pid).Scan(&blocked)

		return err == nil && blocked
	}, time.Second, 5*time.Millisecond, "reclaim did not wait on the concurrent attempt writer")
	require.NoError(t, marker.Commit(t.Context()))

	select {
	case result := <-completed:
		require.NoError(t, result.err)
		assert.False(t, result.found, "committed dispatch marker must prevent replacement")
	case <-ctx.Done():
		t.Fatal("reclaim did not finish after concurrent marker committed")
	}
}
