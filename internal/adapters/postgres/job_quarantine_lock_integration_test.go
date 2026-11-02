//go:build integration

package postgres_test

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres"
	"github.com/RevoTale/cms-go/internal/core/jobs"
)

type quarantineWait struct {
	lock      pgx.Tx
	completed <-chan jobFenceResult
	pid       int64
	stopped   <-chan struct{}
	cancel    context.CancelFunc
}

func blockedQuarantine(t *testing.T, observer *pgx.Conn, lease jobs.Lease) quarantineWait {
	t.Helper()

	lock, err := localeConnection(t).Begin(t.Context())
	require.NoError(t, err)
	cleanupIdentityApplyTransaction(t, lock)
	_, err = lock.Exec(t.Context(), "SELECT job_id FROM job_attempts WHERE job_id = $1 FOR UPDATE",
		lease.Snapshot().JobID.String())
	require.NoError(t, err)
	worker := localeConnection(t)
	pid := int64(worker.PgConn().PID())

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	t.Cleanup(cancel)

	completed := make(chan jobFenceResult, 1)

	go func() {
		applied, queryErr := postgres.NewJobLeaseManager(worker).QuarantineExpired(ctx, jobs.ProvisionIdentity)
		completed <- jobFenceResult{granted: applied, err: queryErr}
	}()

	require.Eventually(t, func() bool { return jobFenceBackendBlocked(t, observer, pid) },
		time.Second, 5*time.Millisecond)

	return quarantineWait{lock: lock, completed: completed, pid: pid, stopped: ctx.Done(), cancel: cancel}
}

func TestJobQuarantineReadsClockAfterHeadLock(t *testing.T) {
	t.Parallel()

	connection, lease := quarantineLease(t, true, 100*time.Millisecond)
	waitJobLeaseExpiry(t, connection, lease)
	wait := blockedQuarantine(t, connection, lease)

	var releaseBound time.Time

	require.NoError(t, connection.QueryRow(t.Context(), "SELECT clock_timestamp()").Scan(&releaseBound))
	require.NoError(t, wait.lock.Rollback(t.Context()))

	select {
	case result := <-wait.completed:
		require.NoError(t, result.err)
		require.True(t, result.granted)
	case <-wait.stopped:
		t.Fatal("quarantine did not finish after head lock released")
	}

	var finished time.Time

	require.NoError(t, connection.QueryRow(t.Context(), "SELECT finished_at FROM jobs WHERE id = $1",
		lease.Snapshot().JobID.String()).Scan(&finished))
	assert.False(t, finished.Before(releaseBound), "authorizing finish time must follow actual head locking")
	assertQuarantinedHead(t, connection, lease)
}

func TestJobQuarantineCancellationStopsActualBlockedSQL(t *testing.T) {
	t.Parallel()

	connection, lease := quarantineLease(t, true, 100*time.Millisecond)
	waitJobLeaseExpiry(t, connection, lease)
	wait := blockedQuarantine(t, connection, lease)
	wait.cancel()

	select {
	case result := <-wait.completed:
		require.ErrorIs(t, result.err, context.Canceled)
		assert.False(t, result.granted)
	case <-time.After(time.Second):
		t.Fatal("blocked quarantine did not honor cancellation")
	}

	require.Eventually(t, func() bool { return !jobFenceBackendBlocked(t, connection, wait.pid) },
		time.Second, 5*time.Millisecond, "backend must stop before head lock release")
	require.NoError(t, wait.lock.Rollback(t.Context()))
	applied, err := postgres.NewJobLeaseManager(localeConnection(t)).QuarantineExpired(t.Context(), jobs.ProvisionIdentity)
	require.NoError(t, err)
	require.True(t, applied)
	assertQuarantinedHead(t, connection, lease)
}
