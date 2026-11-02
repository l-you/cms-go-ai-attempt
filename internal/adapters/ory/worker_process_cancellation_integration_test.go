//go:build integration

package ory_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIdentityWorkerProcessSignalCancelsActiveProviderWithoutSettlement(t *testing.T) {
	t.Parallel()

	fixture := startOryFixture(t)
	fixture.lockLocalMappings(t)
	origin, entered := nativeBlockedCreateOrigin(t, fixture.adminURL)
	process := startWorkerProcess(t, privateWorkerFixtureURL(t), origin)
	require.Eventually(t, func() bool { return process.logs.contains("worker.ready") },
		fixtureCleanupTimeout, fixturePollInterval)

	work := queuePollProvision(t, fixture)

	select {
	case <-entered:
	case <-time.After(fixtureCleanupTimeout):
		t.Fatal("actual worker provider request never reached blocking admission")
	}

	require.NoError(t, process.stop(t))
	assert.True(t, process.logs.contains("worker.stopped"))

	var unchanged bool

	err := fixture.database.admin.QueryRow(t.Context(),
		"SELECT job.job_state = 2 AND job.finished_at IS NULL AND job.error_class IS NULL "+
			"AND attempt.outcome IS NULL AND attempt.finished_at IS NULL AND attempt.dispatched_at IS NOT NULL "+
			"AND job.attempt_count = 1 AND job.lease_owner = attempt.lease_owner "+
			"FROM jobs job JOIN job_attempts attempt ON attempt.job_id = job.id WHERE job.id = $1", work.id).Scan(&unchanged)
	require.NoError(t, err)
	assert.True(t, unchanged, "signal must retain dispatch uncertainty for durable expiry handling")
	_, found, err := directNativeOutcomeDirectory(t, fixture).Find(
		t.Context(), work.input.CommandID, work.input.Email)
	require.NoError(t, err)
	assert.False(t, found, "blocked Create never reached actual provider")
	assert.False(t, process.logs.contains(work.input.Email.String()))
}
