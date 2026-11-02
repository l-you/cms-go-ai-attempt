//go:build integration

package postgres_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres"
	"github.com/RevoTale/cms-go/internal/core/jobs"
)

func TestJobRetryFencingAndBoundaries(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name  string
		check func(*testing.T, jobFenceFactory)
	}{
		{"exact tokens", checkJobFenceTokens},
		{"retry expired and reclaimed ownership", checkJobFenceExpired},
		{"concurrent", checkJobFenceContention},
		{"invalid transaction cancellation", checkJobFenceBoundary},
		{"retry expiry during job lock wait", checkJobFenceExpiryWait},
		{"retry expiry during head lock wait", checkJobAttemptFenceExpiryWait},
		{"committed renewal", checkJobFenceRenewal},
		{"actual SQL cancellation", checkJobFenceCancellation},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			test.check(t, retryFenceFactory(t))
		})
	}
}

func retryFenceFactory(t *testing.T) jobFenceFactory {
	t.Helper()

	return func(manager *postgres.JobLeaseManager) jobFenceOperation {
		return func(ctx context.Context, lease jobs.Lease) (bool, error) {
			// Invalid leases still reach the adapter with a well-formed plan.
			plan, err := jobs.NewRetryPlan(max(lease.Snapshot().Attempt, 1), 0)
			require.NoError(t, err)

			return manager.ScheduleRetry(ctx, lease, plan)
		}
	}
}

func TestJobRetryRejectsInvalidAndMismatchedPlan(t *testing.T) {
	t.Parallel()

	connection, _, lease := failureLease(t, true)
	manager := postgres.NewJobLeaseManager(connection)
	applied, err := manager.ScheduleRetry(t.Context(), lease, jobs.RetryPlan{})
	require.Error(t, err)
	assert.False(t, applied)

	wrong, err := jobs.NewRetryPlan(2, 0)
	require.NoError(t, err)
	applied, err = manager.ScheduleRetry(t.Context(), lease, wrong)
	require.Error(t, err)
	assert.False(t, applied)

	plan, err := jobs.NewRetryPlan(1, 2*time.Second)
	require.NoError(t, err)
	applied, err = manager.ScheduleRetry(t.Context(), lease, plan)
	require.NoError(t, err)
	require.True(t, applied)

	var committed bool

	err = localeConnection(t).QueryRow(t.Context(),
		"SELECT job.job_state = 1 AND job.lease_owner IS NULL AND attempt.outcome = 4 "+
			"AND attempt.error_class = 4 AND attempt.retry_delay_ms = 2000 AND attempt.retry_minimum_ms = 2000 "+
			"AND job.next_run_at = attempt.retry_at AND attempt.dispatched_at IS NOT NULL "+
			"FROM jobs job JOIN job_attempts attempt ON attempt.job_id = job.id WHERE job.id = $1",
		lease.Snapshot().JobID.String()).Scan(&committed)
	require.NoError(t, err)
	assert.True(t, committed)
}
