//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres"
	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/core/jobs"
)

func TestJobDispatchUsesRenewedLeaseAfterLockWait(t *testing.T) {
	t.Parallel()

	checkJobFenceRenewal(t, func(manager *postgres.JobLeaseManager) jobFenceOperation {
		return manager.MarkDispatched
	})
}

func checkJobFenceRenewal(t *testing.T, factory jobFenceFactory) {
	t.Helper()

	connection, _ := committedIdentityJob(t)
	short, err := jobs.NewLeaseDuration(500 * time.Millisecond)
	require.NoError(t, err)
	lease, found, err := postgres.NewJobClaimer(connection).Claim(t.Context(), jobs.ProvisionIdentity, short)
	require.NoError(t, err)
	require.True(t, found)

	commitHeartbeat := holdJobHeartbeat(t, lease)
	worker := localeConnection(t)
	pid := int64(worker.PgConn().PID())

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	results := make(chan jobFenceResult, 1)

	go func() {
		marked, dispatchErr := factory(postgres.NewJobLeaseManager(worker))(ctx, lease)
		results <- jobFenceResult{granted: marked, err: dispatchErr}
	}()

	require.Eventually(t, func() bool {
		var blocked bool

		queryErr := connection.QueryRow(t.Context(),
			"SELECT wait_event_type = 'Lock' FROM pg_stat_activity WHERE pid::bigint = $1", pid).Scan(&blocked)

		return queryErr == nil && blocked
	}, time.Second, 5*time.Millisecond)
	waitJobLeaseExpiry(t, connection, lease)
	require.NoError(t, commitHeartbeat(t.Context()))

	select {
	case result := <-results:
		require.NoError(t, result.err)
		assert.True(t, result.granted, "committed renewal must remain authoritative after job locking")
	case <-ctx.Done():
		t.Fatal("operation did not finish after renewal committed")
	}
}

func holdJobHeartbeat(t *testing.T, lease jobs.Lease) func(context.Context) error {
	t.Helper()

	heartbeat, err := localeConnection(t).Begin(t.Context())
	require.NoError(t, err)
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(t.Context()), time.Second)
		defer cancel()

		rollbackErr := heartbeat.Rollback(ctx)
		if !errors.Is(rollbackErr, pgx.ErrTxClosed) {
			assert.NoError(t, rollbackErr)
		}
	})

	snapshot := lease.Snapshot()
	_, err = sqlgen.New(heartbeat).HeartbeatJob(t.Context(), sqlgen.HeartbeatJobParams{
		JobID:   pgtype.UUID{Bytes: snapshot.JobID.Bytes(), Valid: true},
		OwnerID: pgtype.UUID{Bytes: snapshot.OwnerID.Bytes(), Valid: true},
		Kind:    int16(snapshot.Kind), AttemptNumber: snapshot.Attempt, LeaseMilliseconds: 30000,
	})
	require.NoError(t, err)

	return heartbeat.Commit
}
