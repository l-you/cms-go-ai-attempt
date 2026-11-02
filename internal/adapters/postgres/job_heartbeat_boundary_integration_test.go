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

func TestJobHeartbeatRejectsInvalidInputAndCallerTransaction(t *testing.T) {
	t.Parallel()

	connection, _ := committedIdentityJob(t)
	duration, err := jobs.NewLeaseDuration(30 * time.Second)
	require.NoError(t, err)
	lease, found, err := postgres.NewJobClaimer(connection).Claim(t.Context(), jobs.ProvisionIdentity, duration)
	require.NoError(t, err)
	require.True(t, found)

	manager := postgres.NewJobLeaseManager(connection)
	_, found, err = manager.Heartbeat(t.Context(), jobs.Lease{}, duration)
	require.Error(t, err)
	assert.False(t, found)
	_, found, err = manager.Heartbeat(t.Context(), lease, jobs.LeaseDuration{})
	require.Error(t, err)
	assert.False(t, found)
	_, found, err = postgres.NewJobLeaseManager(nil).Heartbeat(t.Context(), lease, duration)
	require.Error(t, err)
	assert.False(t, found)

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

	_, found, err = manager.Heartbeat(t.Context(), lease, duration)
	require.Error(t, err)
	assert.False(t, found)
	require.NoError(t, transaction.Rollback(t.Context()))

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	_, found, err = manager.Heartbeat(ctx, lease, duration)
	require.ErrorIs(t, err, context.Canceled)
	assert.False(t, found)
	_, found, err = manager.Heartbeat(t.Context(), lease, duration)
	require.NoError(t, err)
	assert.True(t, found)
}
