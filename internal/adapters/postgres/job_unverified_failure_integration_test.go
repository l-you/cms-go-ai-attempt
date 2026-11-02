//go:build integration

package postgres_test

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres"
	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/core/jobs"
)

func TestUnverifiedFailureUsesCurrentDispatchEvidence(t *testing.T) {
	t.Parallel()

	for _, dispatched := range []bool{false, true} {
		name := "before dispatch"
		if dispatched {
			name = "after dispatch"
		}

		t.Run(name, func(t *testing.T) {
			t.Parallel()

			connection, jobID, lease := failureLease(t, dispatched)
			manager := postgres.NewJobLeaseManager(connection)
			applied, err := manager.FailUnverified(t.Context(), lease)
			require.NoError(t, err)
			require.True(t, applied)

			expectedState, expectedClass := jobs.Failed, jobs.KnownFailure
			if dispatched {
				expectedState, expectedClass = jobs.OutcomeUnknown, jobs.UncertainEffect
			}

			assertUnverifiedFailure(t, jobID, expectedState, expectedClass)
			applied, err = manager.FailUnverified(t.Context(), lease)
			require.NoError(t, err)
			assert.False(t, applied)
		})
	}
}

func TestUnverifiedFailureFencing(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name  string
		check func(*testing.T, jobFenceFactory)
	}{
		{"tokens", checkJobFenceTokens},
		{"expired reclaimed", checkJobFenceExpired},
		{"contention", checkJobFenceContention},
		{"invalid transaction canceled", checkJobFenceBoundary},
		{"job lock expiry", checkJobFenceExpiryWait},
		{"attempt lock expiry", checkJobAttemptFenceExpiryWait},
		{"renewal", checkJobFenceRenewal},
		{"SQL cancellation", checkJobFenceCancellation},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			test.check(t, func(manager *postgres.JobLeaseManager) jobFenceOperation {
				return manager.FailUnverified
			})
		})
	}
}

func TestUnverifiedFailureSeesMarkerCommittedDuringJobWait(t *testing.T) {
	t.Parallel()

	connection, jobID, lease := failureLease(t, false)
	marker, err := localeConnection(t).Begin(t.Context())
	require.NoError(t, err)
	cleanupIdentityApplyTransaction(t, marker)

	snapshot := lease.Snapshot()
	marked, err := sqlgen.New(marker).MarkJobDispatched(t.Context(), sqlgen.MarkJobDispatchedParams{
		JobID:   pgtype.UUID{Bytes: snapshot.JobID.Bytes(), Valid: true},
		OwnerID: pgtype.UUID{Bytes: snapshot.OwnerID.Bytes(), Valid: true},
		Kind:    int16(snapshot.Kind), AttemptNumber: snapshot.Attempt,
	})
	require.NoError(t, err)
	require.True(t, marked)

	worker := localeConnection(t)
	pid := int64(worker.PgConn().PID())

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	completed := make(chan jobFenceResult, 1)

	go func() {
		applied, applyErr := postgres.NewJobLeaseManager(worker).FailUnverified(ctx, lease)
		completed <- jobFenceResult{granted: applied, err: applyErr}
	}()

	require.Eventually(t, func() bool { return jobFenceBackendBlocked(t, connection, pid) },
		time.Second, 5*time.Millisecond)
	require.NoError(t, marker.Commit(t.Context()))

	select {
	case result := <-completed:
		require.NoError(t, result.err)
		require.True(t, result.granted)
	case <-ctx.Done():
		t.Fatal("settlement did not finish after marker committed")
	}

	assertUnverifiedFailure(t, jobID, jobs.OutcomeUnknown, jobs.UncertainEffect)
}

func assertUnverifiedFailure(t *testing.T, jobID string, state jobs.State, class jobs.FailureClass) {
	t.Helper()

	var actualState, outcome, actualClass, attemptClass int16

	var finished, attemptFinished time.Time

	var cleared bool

	err := localeConnection(t).QueryRow(t.Context(),
		"SELECT job.job_state, attempt.outcome, job.error_class, attempt.error_class, "+
			"job.finished_at, attempt.finished_at, job.lease_owner IS NULL AND job.lease_expires_at IS NULL "+
			"FROM jobs job JOIN job_attempts attempt ON attempt.job_id = job.id "+
			"AND attempt.attempt_number = job.attempt_count WHERE job.id = $1", jobID).
		Scan(&actualState, &outcome, &actualClass, &attemptClass, &finished, &attemptFinished, &cleared)
	require.NoError(t, err)
	assert.EqualValues(t, state, actualState)
	assert.Equal(t, actualState, outcome)
	assert.EqualValues(t, class, actualClass)
	assert.Equal(t, actualClass, attemptClass)
	assert.True(t, finished.Equal(attemptFinished))
	assert.True(t, cleared)
}
