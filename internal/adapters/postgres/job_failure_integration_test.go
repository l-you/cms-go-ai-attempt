//go:build integration

package postgres_test

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres"
	"github.com/RevoTale/cms-go/internal/core/jobs"
)

func TestJobFailureCommitsExactRetainedOutcome(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name       string
		class      jobs.FailureClass
		dispatched bool
		state      jobs.State
	}{
		{"known before dispatch", jobs.KnownFailure, false, jobs.Failed},
		{"rejected after dispatch", jobs.KnownFailure, true, jobs.Failed},
		{"ambiguous after dispatch", jobs.UncertainEffect, true, jobs.OutcomeUnknown},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			connection, jobID, lease := failureLease(t, test.dispatched)
			manager := postgres.NewJobLeaseManager(connection)
			granted, err := manager.Fail(t.Context(), lease, test.class)
			require.NoError(t, err)
			require.True(t, granted)

			var state, outcome, class, attemptClass int16

			var finished, attemptFinished time.Time

			var cleared, dispatched bool

			err = localeConnection(t).QueryRow(t.Context(),
				"SELECT job.job_state, attempt.outcome, job.error_class, attempt.error_class, "+
					"job.finished_at, attempt.finished_at, job.lease_owner IS NULL AND job.lease_expires_at IS NULL, "+
					"attempt.dispatched_at IS NOT NULL FROM jobs job JOIN job_attempts attempt "+
					"ON attempt.job_id = job.id AND attempt.attempt_number = job.attempt_count WHERE job.id = $1",
				jobID).Scan(&state, &outcome, &class, &attemptClass, &finished, &attemptFinished, &cleared, &dispatched)
			require.NoError(t, err)
			assert.EqualValues(t, test.state, state)
			assert.Equal(t, state, outcome)
			assert.EqualValues(t, test.class, class)
			assert.Equal(t, class, attemptClass)
			assert.True(t, finished.Equal(attemptFinished))
			assert.False(t, finished.After(lease.Snapshot().ExpiresAt))
			assert.True(t, cleared)
			assert.Equal(t, test.dispatched, dispatched)
			granted, err = manager.Fail(t.Context(), lease, test.class)
			require.NoError(t, err)
			assert.False(t, granted)
			granted, err = manager.Succeed(t.Context(), lease)
			require.NoError(t, err)
			assert.False(t, granted)
		})
	}
}

func TestJobFailureRequiresDispatchForUnknown(t *testing.T) {
	t.Parallel()

	connection, _, lease := failureLease(t, false)
	manager := postgres.NewJobLeaseManager(connection)
	granted, err := manager.Fail(t.Context(), lease, jobs.UncertainEffect)
	require.NoError(t, err)
	assert.False(t, granted)
	granted, err = manager.MarkDispatched(t.Context(), lease)
	require.NoError(t, err)
	require.True(t, granted)
	granted, err = manager.Fail(t.Context(), lease, jobs.UncertainEffect)
	require.NoError(t, err)
	assert.True(t, granted)
}

func TestJobFailureFencingAndBoundaries(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name  string
		check func(*testing.T, jobFenceFactory)
	}{
		{"exact tokens", checkJobFenceTokens},
		{"expired reclaimed", checkJobFenceExpired},
		{"concurrent", checkJobFenceContention},
		{"invalid transaction cancellation", checkJobFenceBoundary},
		{"job lock expiry", checkJobFenceExpiryWait},
		{"attempt lock expiry", checkJobAttemptFenceExpiryWait},
		{"committed renewal", checkJobFenceRenewal},
		{"actual SQL cancellation", checkJobFenceCancellation},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			test.check(t, func(manager *postgres.JobLeaseManager) jobFenceOperation {
				return func(ctx context.Context, lease jobs.Lease) (bool, error) {
					return manager.Fail(ctx, lease, jobs.KnownFailure)
				}
			})
		})
	}
}

func failureLease(t *testing.T, dispatched bool) (*pgx.Conn, string, jobs.Lease) {
	t.Helper()

	connection, jobID := committedIdentityJob(t)
	duration, err := jobs.NewLeaseDuration(30 * time.Second)
	require.NoError(t, err)
	lease, found, err := postgres.NewJobClaimer(connection).Claim(t.Context(), jobs.ProvisionIdentity, duration)
	require.NoError(t, err)
	require.True(t, found)

	if dispatched {
		marked, markErr := postgres.NewJobLeaseManager(connection).MarkDispatched(t.Context(), lease)
		require.NoError(t, markErr)
		require.True(t, marked)
	}

	return connection, jobID, lease
}

func TestJobFailureTerminalCannotReenterQueue(t *testing.T) {
	t.Parallel()

	connection, _, lease := failureLease(t, true)
	granted, err := postgres.NewJobLeaseManager(connection).Fail(t.Context(), lease, jobs.UncertainEffect)
	require.NoError(t, err)
	require.True(t, granted)

	duration, err := jobs.NewLeaseDuration(time.Second)
	require.NoError(t, err)
	_, found, err := postgres.NewJobClaimer(connection).Claim(t.Context(), jobs.ProvisionIdentity, duration)
	require.NoError(t, err)
	assert.False(t, found, "unknown external outcome must never be automatically replayed")
	_, err = connection.Exec(t.Context(),
		"UPDATE jobs SET error_class = 2, job_state = 4 WHERE id = $1", lease.Snapshot().JobID.String())
	requireJobSQLState(t, err, "23514")
}
