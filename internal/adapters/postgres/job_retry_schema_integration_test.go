//go:build integration

package postgres_test

import (
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres"
	"github.com/RevoTale/cms-go/internal/core/jobs"
)

func TestJobRetrySchemaRetainsHeadAndWaitsUntilDue(t *testing.T) {
	t.Parallel()

	connection, jobID, lease := failureLease(t, true)
	plan, err := jobs.NewRetryPlan(lease.Snapshot().Attempt, 0)
	require.NoError(t, err)
	require.True(t, callRetryFunction(t, connection, lease, plan.Snapshot()))

	var queued, retained bool

	err = localeConnection(t).QueryRow(t.Context(),
		"SELECT job.job_state = 1 AND job.lease_owner IS NULL AND job.lease_expires_at IS NULL "+
			"AND job.error_class IS NULL AND job.finished_at IS NULL, "+
			"attempt.outcome = 4 AND attempt.error_class = 4 AND attempt.dispatched_at IS NOT NULL "+
			"AND job.next_run_at = attempt.retry_at AND attempt.retry_delay_ms = 1000 "+
			"AND attempt.retry_minimum_ms = 0 AND attempt.finished_at < attempt.lease_expires_at "+
			"FROM jobs job JOIN job_attempts attempt ON attempt.job_id = job.id "+
			"AND attempt.attempt_number = job.attempt_count WHERE job.id = $1", jobID).Scan(&queued, &retained)
	require.NoError(t, err)
	assert.True(t, queued)
	assert.True(t, retained)

	duration, err := jobs.NewLeaseDuration(30 * time.Second)
	require.NoError(t, err)
	_, found, err := postgres.NewJobClaimer(connection).Claim(t.Context(), jobs.ProvisionIdentity, duration)
	require.NoError(t, err)
	require.False(t, found, "retry cannot be claimed before its provider/backoff minimum")
	require.Eventually(t, func() bool {
		var ready bool

		queryErr := connection.QueryRow(t.Context(),
			"SELECT clock_timestamp() >= next_run_at FROM jobs WHERE id = $1", jobID).Scan(&ready)

		return queryErr == nil && ready
	}, 2*time.Second, 5*time.Millisecond)

	next, found, err := postgres.NewJobClaimer(connection).Claim(t.Context(), jobs.ProvisionIdentity, duration)
	require.NoError(t, err)
	require.True(t, found)
	assert.EqualValues(t, 2, next.Snapshot().Attempt)
	assert.NotEqual(t, lease.Snapshot().OwnerID, next.Snapshot().OwnerID)
	assert.False(t, callRetryFunction(t, connection, lease, plan.Snapshot()))
}

func TestJobRetrySchemaCancelQueuedPreservesFailedHead(t *testing.T) {
	t.Parallel()

	connection, jobID, lease := failureLease(t, true)
	plan, err := jobs.NewRetryPlan(lease.Snapshot().Attempt, 0)
	require.NoError(t, err)
	require.True(t, callRetryFunction(t, connection, lease, plan.Snapshot()))
	_, err = connection.Exec(t.Context(),
		"UPDATE jobs SET job_state = 5, finished_at = clock_timestamp(), updated_at = clock_timestamp() WHERE id = $1",
		jobID)
	require.NoError(t, err)

	var preserved bool

	err = connection.QueryRow(t.Context(),
		"SELECT job.job_state = 5 AND job.attempt_count = 1 AND attempt.outcome = 4 AND attempt.error_class = 4 "+
			"AND attempt.dispatched_at IS NOT NULL FROM jobs job JOIN job_attempts attempt "+
			"ON attempt.job_id = job.id WHERE job.id = $1", jobID).Scan(&preserved)
	require.NoError(t, err)
	assert.True(t, preserved)
}

func callRetryFunction(t *testing.T, connection *pgx.Conn, lease jobs.Lease, plan jobs.RetryPlanSnapshot) bool {
	t.Helper()

	snapshot := lease.Snapshot()

	var applied bool

	err := connection.QueryRow(t.Context(),
		"SELECT public.reschedule_owned_job($1::uuid, $2::uuid, $3::smallint, $4::integer, $5::integer, $6::integer)",
		snapshot.JobID.String(), snapshot.OwnerID.String(), int16(snapshot.Kind), snapshot.Attempt,
		plan.DelayMS, plan.ProviderMinimumMS).Scan(&applied)
	require.NoError(t, err)

	return applied
}

func TestJobRetrySchemaBudgetIncludesExpiredClaims(t *testing.T) {
	t.Parallel()

	connection, jobID, lease := retryOrdinalFixture(t, jobs.AutomaticRetryLimit, 30*time.Millisecond)
	assert.False(t, callRetryFunction(t, connection, lease, jobs.RetryPlanSnapshot{
		Attempt: lease.Snapshot().Attempt, DelayMS: 16000, ProviderMinimumMS: 0,
	}))
	waitJobLeaseExpiry(t, connection, lease)

	duration, err := jobs.NewLeaseDuration(time.Second)
	require.NoError(t, err)
	_, found, err := postgres.NewJobClaimer(connection).Claim(t.Context(), jobs.ProvisionIdentity, duration)
	require.NoError(t, err)
	assert.False(t, found, "exhausted claim must close, never create attempt6")

	var exhausted bool

	err = connection.QueryRow(t.Context(),
		"SELECT job.job_state = 4 AND job.error_class = 1 AND job.attempt_count = 5 "+
			"AND attempt.outcome = 4 AND attempt.error_class = 1 AND attempt.finished_at = job.finished_at "+
			"AND job.lease_owner IS NULL FROM jobs job JOIN job_attempts attempt "+
			"ON attempt.job_id = job.id AND attempt.attempt_number = job.attempt_count WHERE job.id = $1",
		jobID).Scan(&exhausted)
	require.NoError(t, err)
	assert.True(t, exhausted)
}

func TestJobRetrySchemaRejectsForgedShortBackoff(t *testing.T) {
	t.Parallel()

	connection, jobID, lease := retryOrdinalFixture(t, 4, 30*time.Second)
	transaction, err := connection.Begin(t.Context())
	require.NoError(t, err)
	cleanupIdentityApplyTransaction(t, transaction)
	_, err = transaction.Exec(t.Context(),
		"WITH instant AS MATERIALIZED (SELECT clock_timestamp() AS checked_at) "+
			"UPDATE job_attempts SET outcome = 4, error_class = 4, finished_at = instant.checked_at, "+
			"retry_delay_ms = 1000, retry_minimum_ms = 0, retry_at = instant.checked_at + interval '1 second' "+
			"FROM instant WHERE job_id = $1 AND attempt_number = $2", jobID, lease.Snapshot().Attempt)
	requireJobSQLState(t, err, "23514")
}

func retryOrdinalFixture(t *testing.T, ordinal int32, finalGrant time.Duration) (*pgx.Conn, string, jobs.Lease) {
	t.Helper()

	connection, jobID := committedIdentityJob(t)
	short, err := jobs.NewLeaseDuration(30 * time.Millisecond)
	require.NoError(t, err)
	final, err := jobs.NewLeaseDuration(finalGrant)
	require.NoError(t, err)

	var lease jobs.Lease

	for attempt := int32(1); attempt <= ordinal; attempt++ {
		duration := short
		if attempt == ordinal {
			duration = final
		}

		current, found, claimErr := postgres.NewJobClaimer(connection).Claim(t.Context(), jobs.ProvisionIdentity, duration)
		require.NoError(t, claimErr)
		require.True(t, found)

		lease = current

		if attempt < ordinal {
			waitJobLeaseExpiry(t, connection, lease)
		}
	}

	return connection, jobID, lease
}

func TestJobRetrySchemaCannotShortenQueueOrForgeFutureClaim(t *testing.T) {
	t.Parallel()

	for _, claim := range []bool{false, true} {
		name := "move next run"
		if claim {
			name = "forge future grant"
		}

		t.Run(name, func(t *testing.T) {
			t.Parallel()

			connection, jobID, lease := failureLease(t, true)
			plan, err := jobs.NewRetryPlan(lease.Snapshot().Attempt, time.Minute)
			require.NoError(t, err)
			require.True(t, callRetryFunction(t, connection, lease, plan.Snapshot()))
			transaction, err := connection.Begin(t.Context())
			require.NoError(t, err)
			cleanupIdentityApplyTransaction(t, transaction)

			if claim {
				_, err = transaction.Exec(t.Context(),
					"UPDATE jobs SET job_state = 2, attempt_count = attempt_count + 1, lease_owner = uuidv7(), "+
						"updated_at = next_run_at, lease_expires_at = next_run_at + interval '30 seconds' WHERE id = $1", jobID)
			} else {
				_, err = transaction.Exec(t.Context(),
					"UPDATE jobs SET next_run_at = clock_timestamp() WHERE id = $1", jobID)
				require.NoError(t, err)
				_, err = transaction.Exec(t.Context(), "SET CONSTRAINTS ALL IMMEDIATE")
			}

			requireJobSQLState(t, err, "23514")
		})
	}
}

func TestJobRetrySchemaCannotQueueOrdinaryFailure(t *testing.T) {
	t.Parallel()

	connection, jobID, _ := failureLease(t, false)
	transaction, err := connection.Begin(t.Context())
	require.NoError(t, err)
	cleanupIdentityApplyTransaction(t, transaction)
	_, err = transaction.Exec(t.Context(),
		"UPDATE job_attempts SET outcome = 4, error_class = 2, finished_at = clock_timestamp() WHERE job_id = $1", jobID)
	require.NoError(t, err)
	_, err = transaction.Exec(t.Context(),
		"UPDATE jobs SET job_state = 1, lease_owner = NULL, lease_expires_at = NULL WHERE id = $1", jobID)
	require.NoError(t, err)
	_, err = transaction.Exec(t.Context(), "SET CONSTRAINTS ALL IMMEDIATE")
	requireJobSQLState(t, err, "23514")
}
