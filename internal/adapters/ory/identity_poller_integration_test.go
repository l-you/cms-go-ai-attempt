//go:build integration

package ory_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres"
	"github.com/RevoTale/cms-go/internal/core/jobs"
)

func TestIdentityPollerNativeAcceptsCommandAfterActualIdleRead(t *testing.T) {
	t.Parallel()

	fixture := startOryFixture(t)
	fixture.lockLocalMappings(t)
	polling := nativePoller(t, fixture.adminURL)

	ctx, cancel := context.WithTimeout(t.Context(), 8*time.Second)

	completed := make(chan error, 1)

	go func() { completed <- polling.poller.Run(ctx) }()

	defer stopNativePoller(t, cancel, completed)

	select {
	case <-polling.idle:
	case <-time.After(time.Second):
		t.Fatal("poller did not return from an actual committed empty claim")
	}

	work := queuePollProvision(t, fixture)
	waitPollState(t, fixture, work.id, jobs.Succeeded)
	assertPollProvisioned(t, fixture, work, 1)
	assert.Zero(t, polling.failures.count.Load())
}

func TestIdentityPollerNativeWaitsForDurableRetry(t *testing.T) {
	t.Parallel()

	fixture := startOryFixture(t)
	fixture.lockLocalMappings(t)
	work := queuePollProvision(t, fixture)
	origin, calls := nativeRateLimitedOrigin(t, fixture.adminURL)
	polling := nativePoller(t, origin)

	ctx, cancel := context.WithTimeout(t.Context(), 8*time.Second)

	completed := make(chan error, 1)

	go func() { completed <- polling.poller.Run(ctx) }()

	defer stopNativePoller(t, cancel, completed)

	require.Eventually(t, func() bool {
		var waiting bool

		err := fixture.database.admin.QueryRow(t.Context(),
			"SELECT job.job_state = 1 AND job.attempt_count = 1 AND job.next_run_at > clock_timestamp() "+
				"AND attempt.outcome = 4 AND attempt.error_class = 4 AND attempt.retry_minimum_ms = 2000 "+
				"FROM jobs job JOIN job_attempts attempt ON attempt.job_id = job.id WHERE job.id = $1", work.id).Scan(&waiting)

		return err == nil && waiting
	}, time.Second, fixturePollInterval)
	assert.EqualValues(t, 1, calls.attempts.Load())
	assert.Zero(t, calls.forwarded.Load())
	waitPollState(t, fixture, work.id, jobs.Succeeded)
	assertPollProvisioned(t, fixture, work, 2)
	assert.EqualValues(t, 2, calls.attempts.Load())
	assert.EqualValues(t, 1, calls.forwarded.Load())
	assert.Zero(t, polling.failures.count.Load())
}

func TestIdentityPollerNativeQuarantinesAcceptedLostReplyWithoutReplay(t *testing.T) {
	t.Parallel()

	fixture := startOryFixture(t)
	work := fixture.provisionWorkFor(t, 500*time.Millisecond)
	origin, calls := nativeReplyLossOrigin(t, fixture.adminURL, false)
	require.Error(t, identityExecutor(t, work.connection, origin).Execute(t.Context(), work.lease))
	polling := nativePoller(t, origin)

	ctx, cancel := context.WithTimeout(t.Context(), 8*time.Second)

	completed := make(chan error, 1)

	go func() { completed <- polling.poller.Run(ctx) }()

	defer stopNativePoller(t, cancel, completed)

	waitPollState(t, fixture, work.lease.Snapshot().JobID.String(), jobs.OutcomeUnknown)

	var exact bool

	err := fixture.database.admin.QueryRow(t.Context(),
		"SELECT job.attempt_count = 1 AND job.error_class = 1 AND attempt.outcome = 6 "+
			"AND attempt.error_class = 1 AND attempt.dispatched_at IS NOT NULL "+
			"AND attempt.finished_at = job.finished_at AND attempt.finished_at >= attempt.lease_expires_at "+
			"FROM jobs job JOIN job_attempts attempt ON attempt.job_id = job.id WHERE job.id = $1",
		work.lease.Snapshot().JobID.String()).Scan(&exact)
	require.NoError(t, err)
	assert.True(t, exact)
	remote, found, err := directNativeOutcomeDirectory(t, fixture).Find(
		t.Context(), work.input.CommandID, work.input.Email)
	require.NoError(t, err)
	require.True(t, found)
	_, found, err = postgres.NewUserReader(fixture.database.admin).Find(t.Context(), remote)
	require.NoError(t, err)
	assert.False(t, found)
	assert.EqualValues(t, 1, calls.creates.Load())
	assert.Zero(t, polling.failures.count.Load())
}
