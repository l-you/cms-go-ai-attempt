//go:build integration

package postgres_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres"
	"github.com/RevoTale/cms-go/internal/core/jobs"
)

func quarantineLease(t *testing.T, marked bool, grant time.Duration) (*pgx.Conn, jobs.Lease) {
	t.Helper()

	connection, _ := committedIdentityJob(t)
	duration, err := jobs.NewLeaseDuration(grant)
	require.NoError(t, err)
	lease, found, err := postgres.NewJobClaimer(connection).Claim(t.Context(), jobs.ProvisionIdentity, duration)
	require.NoError(t, err)
	require.True(t, found)

	if marked {
		applied, markErr := postgres.NewJobLeaseManager(connection).MarkDispatched(t.Context(), lease)
		require.NoError(t, markErr)
		require.True(t, applied)
	}

	return connection, lease
}

func TestJobQuarantineCommitsExpiredMarkedHeadWithoutReplay(t *testing.T) {
	t.Parallel()

	connection, lease := quarantineLease(t, true, 100*time.Millisecond)
	waitJobLeaseExpiry(t, connection, lease)
	manager := postgres.NewJobLeaseManager(connection)
	applied, err := manager.QuarantineExpired(t.Context(), jobs.ProvisionIdentity)
	require.NoError(t, err)
	require.True(t, applied)
	assertQuarantinedHead(t, localeConnection(t), lease)
	applied, err = manager.QuarantineExpired(t.Context(), jobs.ProvisionIdentity)
	require.NoError(t, err)
	assert.False(t, applied)
	applied, err = manager.Succeed(t.Context(), lease)
	require.NoError(t, err)
	assert.False(t, applied)

	duration, err := jobs.NewLeaseDuration(time.Second)
	require.NoError(t, err)
	_, found, err := postgres.NewJobClaimer(connection).Claim(t.Context(), jobs.ProvisionIdentity, duration)
	require.NoError(t, err)
	assert.False(t, found)
	_, err = connection.Exec(t.Context(), "UPDATE jobs SET job_state = 1, finished_at = NULL, "+
		"error_class = NULL WHERE id = $1",
		lease.Snapshot().JobID.String())
	requireJobSQLState(t, err, "23514")
}

func assertQuarantinedHead(t *testing.T, observer *pgx.Conn, lease jobs.Lease) {
	t.Helper()

	var exact bool

	err := observer.QueryRow(t.Context(),
		"SELECT job.job_state = 6 AND job.error_class = 1 AND job.lease_owner IS NULL "+
			"AND job.lease_expires_at IS NULL AND job.attempt_count = $2 "+
			"AND attempt.outcome = 6 AND attempt.error_class = 1 AND attempt.dispatched_at IS NOT NULL "+
			"AND attempt.finished_at = job.finished_at AND job.updated_at = job.finished_at "+
			"AND attempt.finished_at >= attempt.lease_expires_at AND attempt.lease_owner = $3::uuid "+
			"AND attempt.retry_at IS NULL AND (SELECT count(*) FROM job_attempts WHERE job_id = job.id) = $2 "+
			"FROM jobs job JOIN job_attempts attempt ON attempt.job_id = job.id "+
			"AND attempt.attempt_number = job.attempt_count WHERE job.id = $1",
		lease.Snapshot().JobID.String(), lease.Snapshot().Attempt, lease.Snapshot().OwnerID.String()).Scan(&exact)
	require.NoError(t, err)
	assert.True(t, exact, "quarantine must close only the current retained attempt without inventing another claim")
}

func TestJobQuarantineTwentyConnectionsHaveOneWinner(t *testing.T) {
	t.Parallel()

	connection, lease := quarantineLease(t, true, 100*time.Millisecond)
	waitJobLeaseExpiry(t, connection, lease)

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	start := make(chan struct{})
	results := make(chan jobFenceResult, 20)

	var workers sync.WaitGroup

	for range cap(results) {
		manager := postgres.NewJobLeaseManager(localeConnection(t))

		workers.Go(func() {
			<-start

			granted, err := manager.QuarantineExpired(ctx, jobs.ProvisionIdentity)
			results <- jobFenceResult{granted: granted, err: err}
		})
	}

	close(start)
	workers.Wait()
	close(results)

	winners := 0

	for result := range results {
		require.NoError(t, result.err)

		if result.granted {
			winners++
		}
	}

	assert.Equal(t, 1, winners)
	assertQuarantinedHead(t, connection, lease)
}

func TestJobQuarantineRetainsReclaimedHistory(t *testing.T) {
	t.Parallel()

	connection, jobID, lease := retryOrdinalFixture(t, 2, 100*time.Millisecond)
	marked, err := postgres.NewJobLeaseManager(connection).MarkDispatched(t.Context(), lease)
	require.NoError(t, err)
	require.True(t, marked)
	waitJobLeaseExpiry(t, connection, lease)
	applied, err := postgres.NewJobLeaseManager(connection).QuarantineExpired(t.Context(), jobs.ProvisionIdentity)
	require.NoError(t, err)
	require.True(t, applied)
	assertQuarantinedHead(t, connection, lease)

	var retained bool

	err = connection.QueryRow(t.Context(),
		"SELECT outcome = 4 AND error_class = 1 AND dispatched_at IS NULL FROM job_attempts "+
			"WHERE job_id = $1 AND attempt_number = 1", jobID).Scan(&retained)
	require.NoError(t, err)
	assert.True(t, retained)
}
