//go:build integration

package ory_test

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/jobs"
)

func TestIdentityPollerNativeReportsSQLTimeoutAndRecoversAfterBackoff(t *testing.T) {
	t.Parallel()

	fixture := startOryFixture(t)
	fixture.lockLocalMappings(t)
	work := queuePollProvision(t, fixture)
	polling := nativePollerWithBackoff(t, fixture.adminURL, 500*time.Millisecond)
	lock, err := fixture.database.admin.Begin(t.Context())
	require.NoError(t, err)
	t.Cleanup(func() {
		ctx, cancel := cleanupContext(t)
		defer cancel()

		rollbackErr := lock.Rollback(ctx)
		if rollbackErr != nil {
			assert.ErrorIs(t, rollbackErr, pgx.ErrTxClosed)
		}
	})

	_, err = lock.Exec(t.Context(), "LOCK TABLE jobs IN ACCESS EXCLUSIVE MODE")
	require.NoError(t, err)

	observer := identityWorkConnection(t)

	ctx, cancel := context.WithTimeout(t.Context(), 8*time.Second)

	completed := make(chan error, 1)

	go func() { completed <- polling.poller.Run(ctx) }()

	defer stopNativePoller(t, cancel, completed)

	require.Eventually(t, func() bool {
		var blocked bool

		queryErr := observer.QueryRow(t.Context(),
			"SELECT state = 'active' AND wait_event_type = 'Lock' FROM pg_stat_activity WHERE pid::bigint = $1",
			int64(polling.pid)).Scan(&blocked)

		return queryErr == nil && blocked
	}, time.Second, fixturePollInterval)
	require.Eventually(t, func() bool { return polling.failures.count.Load() == 1 },
		2*time.Second, fixturePollInterval)

	var state string

	err = observer.QueryRow(t.Context(),
		"SELECT state FROM pg_stat_activity WHERE pid::bigint = $1", int64(polling.pid)).Scan(&state)
	require.NoError(t, err)
	require.Equal(t, "idle", state, "timed-out SQL must stop and backoff before the table lock is released")
	require.NoError(t, lock.Rollback(t.Context()))
	waitPollState(t, fixture, work.id, jobs.Succeeded)
	assertPollProvisioned(t, fixture, work, 1)
	assert.EqualValues(t, 1, polling.failures.count.Load())
}
