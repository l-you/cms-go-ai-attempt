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
)

func TestIdentityJobApplyRollsBackAfterUniqueWaitAcrossExpiry(t *testing.T) {
	t.Parallel()

	fixture := newProvisionApplyFixture(t, 500*time.Millisecond)
	blocker, err := localeConnection(t).Begin(t.Context())
	require.NoError(t, err)
	cleanupIdentityApplyTransaction(t, blocker)
	_, err = blocker.Exec(t.Context(),
		"INSERT INTO cms_users (id, ory_identity_id, email, user_role, active) "+
			"VALUES (uuidv7(), $1, $2, 1, false)", fixture.remoteID.String(), fixture.input.Email.String())
	require.NoError(t, err)
	verifyIdentityApplyWaitExpiry(t, fixture, blocker)
}

func TestIdentityJobApplyRollsBackAfterAttemptWaitAcrossExpiry(t *testing.T) {
	t.Parallel()

	fixture := newProvisionApplyFixture(t, 500*time.Millisecond)
	blocker, err := localeConnection(t).Begin(t.Context())
	require.NoError(t, err)
	cleanupIdentityApplyTransaction(t, blocker)
	_, err = blocker.Exec(t.Context(),
		"SELECT job_id FROM job_attempts WHERE job_id = $1 FOR UPDATE", fixture.jobID)
	require.NoError(t, err)
	verifyIdentityApplyWaitExpiry(t, fixture, blocker)
}

func verifyIdentityApplyWaitExpiry(t *testing.T, fixture provisionApplyFixture, blocker pgx.Tx) {
	t.Helper()

	worker := localeConnection(t)
	pid := int64(worker.PgConn().PID())

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	completed := make(chan jobFenceResult, 1)

	go func() {
		applied, err := postgres.NewJobLeaseManager(worker).ApplyProvision(
			ctx, fixture.lease, fixture.input, fixture.remoteID)
		completed <- jobFenceResult{granted: applied, err: err}
	}()

	require.Eventually(t, func() bool {
		var waiting bool

		queryErr := fixture.connection.QueryRow(t.Context(),
			"SELECT wait_event_type = 'Lock' FROM pg_stat_activity WHERE pid::bigint = $1", pid).Scan(&waiting)

		return queryErr == nil && waiting
	}, time.Second, 5*time.Millisecond)

	var fresh bool

	err := fixture.connection.QueryRow(t.Context(), "SELECT clock_timestamp() < $1::timestamptz",
		fixture.lease.Snapshot().ExpiresAt).Scan(&fresh)
	require.NoError(t, err)
	require.True(t, fresh, "result must block while its original lease is still fresh")
	waitJobLeaseExpiry(t, fixture.connection, fixture.lease)
	require.NoError(t, blocker.Rollback(t.Context()))

	select {
	case result := <-completed:
		require.NoError(t, result.err)
		assert.False(t, result.granted)
	case <-ctx.Done():
		t.Fatal("identity result did not finish after the owned blocker rolled back")
	}

	assertProvisionMappingCount(t, fixture, 0)

	var state int16

	err = fixture.connection.QueryRow(t.Context(), "SELECT job_state FROM jobs WHERE id = $1",
		fixture.jobID).Scan(&state)
	require.NoError(t, err)
	assert.EqualValues(t, 2, state)
}

func cleanupIdentityApplyTransaction(t *testing.T, transaction pgx.Tx) {
	t.Helper()

	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(t.Context()), time.Second)
		defer cancel()

		rollbackErr := transaction.Rollback(ctx)
		if !errors.Is(rollbackErr, pgx.ErrTxClosed) {
			assert.NoError(t, rollbackErr)
		}
	})
}

func TestIdentityJobApplyRejectsJobWaitAcrossExpiry(t *testing.T) {
	t.Parallel()

	fixture := newProvisionApplyFixture(t, 500*time.Millisecond)
	blocker, err := localeConnection(t).Begin(t.Context())
	require.NoError(t, err)
	cleanupIdentityApplyTransaction(t, blocker)
	_, err = blocker.Exec(t.Context(), "SELECT id FROM jobs WHERE id = $1 FOR UPDATE", fixture.jobID)
	require.NoError(t, err)
	verifyIdentityApplyWaitExpiry(t, fixture, blocker)
}
