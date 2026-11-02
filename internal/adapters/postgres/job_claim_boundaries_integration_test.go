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

func TestJobClaimSkipsLockedCandidate(t *testing.T) {
	t.Parallel()

	connection, jobID := committedIdentityJob(t)
	blocker, err := localeConnection(t).Begin(t.Context())
	require.NoError(t, err)
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(t.Context()), time.Second)
		defer cancel()

		rollbackErr := blocker.Rollback(ctx)
		if !errors.Is(rollbackErr, pgx.ErrTxClosed) {
			assert.NoError(t, rollbackErr)
		}
	})

	_, err = blocker.Exec(t.Context(), "SELECT id FROM jobs WHERE id = $1 FOR UPDATE", jobID)
	require.NoError(t, err)
	duration, err := jobs.NewLeaseDuration(30 * time.Second)
	require.NoError(t, err)

	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()

	_, found, err := postgres.NewJobClaimer(connection).Claim(ctx, jobs.ProvisionIdentity, duration)
	require.NoError(t, err, "locked candidate must be skipped, not waited on until timeout")
	assert.False(t, found)
	require.NoError(t, blocker.Rollback(t.Context()))
	_, found, err = postgres.NewJobClaimer(connection).Claim(t.Context(), jobs.ProvisionIdentity, duration)
	require.NoError(t, err)
	assert.True(t, found)
}

func TestJobClaimRejectsCallerTransaction(t *testing.T) {
	t.Parallel()

	transaction := localeTransaction(t)
	jobID := insertIdentityJob(t, transaction)
	duration, err := jobs.NewLeaseDuration(30 * time.Second)
	require.NoError(t, err)
	_, found, err := postgres.NewJobClaimer(transaction.Conn()).Claim(t.Context(), jobs.ProvisionIdentity, duration)
	require.Error(t, err)
	assert.False(t, found)

	var state int16

	err = transaction.QueryRow(t.Context(), "SELECT job_state FROM jobs WHERE id = $1", jobID).Scan(&state)
	require.NoError(t, err)
	assert.EqualValues(t, jobs.Queued, state)
}

func TestJobClaimRespectsKindScheduleAndCancellation(t *testing.T) {
	t.Parallel()

	connection, jobID := committedIdentityJob(t)
	duration, err := jobs.NewLeaseDuration(30 * time.Second)
	require.NoError(t, err)

	claimer := postgres.NewJobClaimer(connection)

	_, found, err := claimer.Claim(t.Context(), jobs.DeactivateIdentity, duration)
	require.NoError(t, err)
	assert.False(t, found)

	_, err = connection.Exec(t.Context(),
		"UPDATE jobs SET next_run_at = clock_timestamp() + interval '1 hour' WHERE id = $1", jobID)
	require.NoError(t, err)
	_, found, err = claimer.Claim(t.Context(), jobs.ProvisionIdentity, duration)
	require.NoError(t, err)
	assert.False(t, found)

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	_, found, err = claimer.Claim(ctx, jobs.ProvisionIdentity, duration)
	require.ErrorIs(t, err, context.Canceled)
	assert.False(t, found)

	var missing jobs.LeaseDuration

	_, _, err = claimer.Claim(t.Context(), jobs.ProvisionIdentity, missing)
	require.Error(t, err)
	_, _, err = claimer.Claim(t.Context(), 0, duration)
	require.Error(t, err)
	_, _, err = postgres.NewJobClaimer(nil).Claim(t.Context(), jobs.ProvisionIdentity, duration)
	require.Error(t, err)
}

func TestJobClaimPriorityAndUniqueOwners(t *testing.T) {
	t.Parallel()

	connection, firstID := committedIdentityJob(t)
	secondID := insertIdentityJob(t, connection)
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(t.Context()), time.Second)
		defer cancel()

		_, err := connection.Exec(ctx, "DELETE FROM jobs WHERE id = $1", secondID)
		assert.NoError(t, err)
	})

	_, err := connection.Exec(t.Context(), "UPDATE jobs SET priority = 10 WHERE id = $1", secondID)
	require.NoError(t, err)
	duration, err := jobs.NewLeaseDuration(30 * time.Second)
	require.NoError(t, err)

	claimer := postgres.NewJobClaimer(connection)
	first, found, err := claimer.Claim(t.Context(), jobs.ProvisionIdentity, duration)
	require.NoError(t, err)
	require.True(t, found)
	assert.Equal(t, secondID, first.Snapshot().JobID.String())
	second, found, err := claimer.Claim(t.Context(), jobs.ProvisionIdentity, duration)
	require.NoError(t, err)
	require.True(t, found)
	assert.Equal(t, firstID, second.Snapshot().JobID.String())
	assert.NotEqual(t, first.Snapshot().OwnerID, second.Snapshot().OwnerID)
}
