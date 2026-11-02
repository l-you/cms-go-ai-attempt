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

func TestJobCompletionRejectsInvalidInputAndCallerTransaction(t *testing.T) {
	t.Parallel()

	connection, _ := committedIdentityJob(t)
	duration, err := jobs.NewLeaseDuration(30 * time.Second)
	require.NoError(t, err)
	lease, found, err := postgres.NewJobClaimer(connection).Claim(t.Context(), jobs.ProvisionIdentity, duration)
	require.NoError(t, err)
	require.True(t, found)

	manager := postgres.NewJobLeaseManager(connection)
	completed, err := manager.Succeed(t.Context(), jobs.Lease{})
	require.Error(t, err)
	assert.False(t, completed)
	completed, err = postgres.NewJobLeaseManager(nil).Succeed(t.Context(), lease)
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

	completed, err = manager.Succeed(t.Context(), lease)
	require.Error(t, err)
	assert.False(t, completed)
	require.NoError(t, transaction.Rollback(t.Context()))

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	completed, err = manager.Succeed(ctx, lease)
	require.ErrorIs(t, err, context.Canceled)
	assert.False(t, completed)
	completed, err = manager.Succeed(t.Context(), lease)
	require.NoError(t, err)
	assert.True(t, completed)
}
