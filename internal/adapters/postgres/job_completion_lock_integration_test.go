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

func TestJobCompletionWaitingAcrossExpiryCannotSucceed(t *testing.T) {
	t.Parallel()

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

	_, err = lock.Exec(t.Context(), "SELECT id FROM jobs WHERE id = $1 FOR UPDATE", jobID)
	require.NoError(t, err)
	worker := localeConnection(t)
	pid := int64(worker.PgConn().PID())

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	completed := make(chan jobCompletionResult, 1)

	go func() {
		succeeded, completionErr := postgres.NewJobLeaseManager(worker).Succeed(ctx, lease)
		completed <- jobCompletionResult{succeeded: succeeded, err: completionErr}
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
	require.True(t, alive, "completion must start and block while its lease is still fresh")
	waitJobLeaseExpiry(t, connection, lease)
	require.NoError(t, lock.Rollback(t.Context()))

	select {
	case result := <-completed:
		require.NoError(t, result.err)
		assert.False(t, result.succeeded, "expiry must be checked after acquiring the job row lock")
	case <-ctx.Done():
		t.Fatal("completion did not finish after lock released")
	}
}

type jobCompletionResult struct {
	succeeded bool
	err       error
}
