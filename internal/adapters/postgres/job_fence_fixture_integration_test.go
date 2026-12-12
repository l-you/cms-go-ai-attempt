//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres"
	"github.com/RevoTale/cms-go/internal/core/jobs"
)

type jobFenceOperation func(context.Context, jobs.Lease) (bool, error)
type jobFenceFactory func(*postgres.JobLeaseManager) jobFenceOperation

type jobFenceResult struct {
	granted bool
	err     error
}

func checkJobFenceBoundary(t *testing.T, factory jobFenceFactory) {
	t.Helper()

	connection, _ := committedIdentityJob(t)
	duration, err := jobs.NewLeaseDuration(30 * time.Second)
	require.NoError(t, err)
	lease, found, err := postgres.NewJobClaimer(connection).Claim(t.Context(), jobs.ProvisionIdentity, duration)
	require.NoError(t, err)
	require.True(t, found)

	operation := factory(postgres.NewJobLeaseManager(connection))
	completed, err := operation(t.Context(), jobs.Lease{})
	require.Error(t, err)
	assert.False(t, completed)
	completed, err = factory(postgres.NewJobLeaseManager(nil))(t.Context(), lease)
	require.Error(t, err)
	assert.False(t, completed)

	transaction, err := connection.Begin(t.Context())
	require.NoError(t, err)
	t.Cleanup(func() {
		cleanup, stop := context.WithTimeout(context.WithoutCancel(t.Context()), time.Second)
		defer stop()

		rollbackErr := transaction.Rollback(cleanup)
		if !errors.Is(rollbackErr, pgx.ErrTxClosed) {
			assert.NoError(t, rollbackErr)
		}
	})

	completed, err = operation(t.Context(), lease)
	require.Error(t, err)
	assert.False(t, completed)
	require.NoError(t, transaction.Rollback(t.Context()))

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	completed, err = operation(ctx, lease)
	require.ErrorIs(t, err, context.Canceled)
	assert.False(t, completed)
	completed, err = operation(t.Context(), lease)
	require.NoError(t, err)
	assert.True(t, completed)
}

func checkJobFenceExpired(t *testing.T, factory jobFenceFactory) {
	t.Helper()

	connection, _ := committedIdentityJob(t)
	short, err := jobs.NewLeaseDuration(30 * time.Millisecond)
	require.NoError(t, err)

	claimer := postgres.NewJobClaimer(connection)
	first, found, err := claimer.Claim(t.Context(), jobs.ProvisionIdentity, short)
	require.NoError(t, err)
	require.True(t, found)
	waitJobLeaseExpiry(t, connection, first)

	operation := factory(postgres.NewJobLeaseManager(connection))
	completed, err := operation(t.Context(), first)
	require.NoError(t, err)
	assert.False(t, completed)

	duration, err := jobs.NewLeaseDuration(30 * time.Second)
	require.NoError(t, err)
	second, found, err := claimer.Claim(t.Context(), jobs.ProvisionIdentity, duration)
	require.NoError(t, err)
	require.True(t, found)
	completed, err = operation(t.Context(), first)
	require.NoError(t, err)
	assert.False(t, completed)
	completed, err = operation(t.Context(), second)
	require.NoError(t, err)
	assert.True(t, completed)
}

func checkJobFenceContention(t *testing.T, factory jobFenceFactory) {
	t.Helper()

	connection, _ := committedIdentityJob(t)
	duration, err := jobs.NewLeaseDuration(30 * time.Second)
	require.NoError(t, err)
	lease, found, err := postgres.NewJobClaimer(connection).Claim(t.Context(), jobs.ProvisionIdentity, duration)
	require.NoError(t, err)
	require.True(t, found)

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	results := make(chan jobFenceResult, 20)
	start := make(chan struct{})

	var workers sync.WaitGroup

	for range cap(results) {
		operation := factory(postgres.NewJobLeaseManager(localeConnection(t)))

		workers.Go(func() {
			<-start

			succeeded, completionErr := operation(ctx, lease)
			results <- jobFenceResult{granted: succeeded, err: completionErr}
		})
	}

	close(start)
	workers.Wait()
	close(results)

	successes := 0

	for result := range results {
		require.NoError(t, result.err)

		if result.granted {
			successes++
		}
	}

	assert.Equal(t, 1, successes)
}

func checkJobFenceExpiryWait(t *testing.T, factory jobFenceFactory) {
	t.Helper()
	checkJobFenceExpiryLock(t, factory, false)
}

func checkJobAttemptFenceExpiryWait(t *testing.T, factory jobFenceFactory) {
	t.Helper()
	checkJobFenceExpiryLock(t, factory, true)
}

func checkJobFenceExpiryLock(t *testing.T, factory jobFenceFactory, attempt bool) {
	t.Helper()

	connection, jobID := committedIdentityJob(t)
	duration, err := jobs.NewLeaseDuration(500 * time.Millisecond)
	require.NoError(t, err)
	lease, found, err := postgres.NewJobClaimer(connection).Claim(t.Context(), jobs.ProvisionIdentity, duration)
	require.NoError(t, err)
	require.True(t, found)
	lock, err := localeConnection(t).Begin(t.Context())
	require.NoError(t, err)
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(t.Context()), time.Second)
		defer cancel()

		rollbackErr := lock.Rollback(ctx)
		if !errors.Is(rollbackErr, pgx.ErrTxClosed) {
			assert.NoError(t, rollbackErr)
		}
	})

	query := "SELECT id FROM jobs WHERE id = $1 FOR UPDATE"
	if attempt {
		query = "SELECT job_id FROM job_attempts WHERE job_id = $1 FOR UPDATE"
	}

	_, err = lock.Exec(t.Context(), query, jobID)
	require.NoError(t, err)
	worker := localeConnection(t)
	pid := int64(worker.PgConn().PID())

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	results := make(chan jobFenceResult, 1)

	go func() {
		succeeded, completionErr := factory(postgres.NewJobLeaseManager(worker))(ctx, lease)
		results <- jobFenceResult{granted: succeeded, err: completionErr}
	}()

	require.Eventually(t, func() bool {
		var blocked bool

		queryErr := connection.QueryRow(t.Context(),
			"SELECT wait_event_type = 'Lock' FROM pg_stat_activity WHERE pid::bigint = $1", pid).Scan(&blocked)

		return queryErr == nil && blocked
	}, time.Second, 5*time.Millisecond)

	var alive bool

	err = connection.QueryRow(t.Context(), "SELECT clock_timestamp() < $1::timestamptz",
		lease.Snapshot().ExpiresAt).Scan(&alive)
	require.NoError(t, err)
	require.True(t, alive, "operation must start and block while its lease is still fresh")
	waitJobLeaseExpiry(t, connection, lease)
	require.NoError(t, lock.Rollback(t.Context()))

	select {
	case result := <-results:
		require.NoError(t, result.err)
		assert.False(t, result.granted, "expiry must be checked after acquiring the owned row lock")
	case <-ctx.Done():
		t.Fatal("operation did not finish after lock released")
	}
}

func checkJobFenceTokens(t *testing.T, factory jobFenceFactory) {
	t.Helper()

	connection, _ := committedIdentityJob(t)
	duration, err := jobs.NewLeaseDuration(30 * time.Second)
	require.NoError(t, err)
	lease, found, err := postgres.NewJobClaimer(connection).Claim(t.Context(), jobs.ProvisionIdentity, duration)
	require.NoError(t, err)
	require.True(t, found)

	operation := factory(postgres.NewJobLeaseManager(connection))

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
		completed, completionErr := operation(t.Context(), other)
		require.NoError(t, completionErr)
		assert.False(t, completed)
	}

	completed, err := operation(t.Context(), lease)
	require.NoError(t, err)
	assert.True(t, completed)
}

func checkJobFenceCancellation(t *testing.T, factory jobFenceFactory) {
	t.Helper()

	connection, jobID := committedIdentityJob(t)
	duration, err := jobs.NewLeaseDuration(30 * time.Second)
	require.NoError(t, err)
	lease, found, err := postgres.NewJobClaimer(connection).Claim(t.Context(), jobs.ProvisionIdentity, duration)
	require.NoError(t, err)
	require.True(t, found)
	blocker, err := localeConnection(t).Begin(t.Context())
	require.NoError(t, err)
	cleanupIdentityApplyTransaction(t, blocker)
	_, err = blocker.Exec(t.Context(), "SELECT id FROM jobs WHERE id = $1 FOR UPDATE", jobID)
	require.NoError(t, err)

	worker := localeConnection(t)
	pid := int64(worker.PgConn().PID())

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	results := make(chan jobFenceResult, 1)

	go func() {
		granted, operationErr := factory(postgres.NewJobLeaseManager(worker))(ctx, lease)
		results <- jobFenceResult{granted: granted, err: operationErr}
	}()

	require.Eventually(t, func() bool { return jobFenceBackendBlocked(t, connection, pid) },
		time.Second, 5*time.Millisecond)
	cancel()

	select {
	case result := <-results:
		require.ErrorIs(t, result.err, context.Canceled)
		assert.False(t, result.granted)
	case <-time.After(time.Second):
		t.Fatal("blocked fence did not honor cancellation")
	}

	require.Eventually(t, func() bool { return !jobFenceBackendBlocked(t, connection, pid) },
		time.Second, 5*time.Millisecond, "backend remained blocked before lock release")
	require.NoError(t, blocker.Rollback(t.Context()))
	granted, err := factory(postgres.NewJobLeaseManager(localeConnection(t)))(t.Context(), lease)
	require.NoError(t, err)
	assert.True(t, granted, "canceled SQL must not prematurely finish the durable attempt")
}

func jobFenceBackendBlocked(t *testing.T, observer *pgx.Conn, pid int64) bool {
	t.Helper()

	return postgresBackendWaitingOnLock(t.Context(), t, observer, pid)
}

func postgresBackendWaitingOnLock(ctx context.Context, t *testing.T, observer *pgx.Conn, pid int64) bool {
	t.Helper()

	var blocked bool

	err := observer.QueryRow(ctx,
		"SELECT EXISTS (SELECT 1 FROM pg_stat_activity WHERE pid::bigint = $1 "+
			"AND state = 'active' AND wait_event_type = 'Lock')", pid).Scan(&blocked)
	require.NoError(t, err)

	return blocked
}
