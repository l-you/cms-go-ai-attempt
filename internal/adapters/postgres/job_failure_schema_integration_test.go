//go:build integration

package postgres_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres"
	"github.com/RevoTale/cms-go/internal/core/jobs"
)

func TestJobFailureRejectsInvalidActiveClass(t *testing.T) {
	t.Parallel()

	connection, _, lease := failureLease(t, false)
	manager := postgres.NewJobLeaseManager(connection)

	for _, class := range []jobs.FailureClass{0, jobs.LeaseExpired, 4, 32767} {
		completed, err := manager.Fail(t.Context(), lease, class)
		require.Error(t, err)
		assert.False(t, completed)
	}

	completed, err := manager.Fail(t.Context(), lease, jobs.KnownFailure)
	require.NoError(t, err)
	assert.True(t, completed)
}

func TestJobFailureSchemaRejectsMalformedOutcomes(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name        string
		assignments string
		late        bool
	}{
		{"unknown without dispatch", "outcome = 6, error_class = 3", false},
		{"unknown known class", "outcome = 6, error_class = 2, dispatched_at = started_at", false},
		{"known uncertain class", "outcome = 4, error_class = 3", false},
		{"unknown class", "outcome = 4, error_class = 32767", false},
		{"null class", "outcome = 4, error_class = NULL", false},
		{"expiry too early", "outcome = 4, error_class = 1", false},
		{"known after expiry", "outcome = 4, error_class = 2", true},
		{"unknown after expiry", "outcome = 6, error_class = 3, dispatched_at = started_at, " +
			"provider_request_id = NULL", true},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			transaction := localeTransaction(t)
			jobID := insertIdentityJob(t, transaction)
			appendSchemaAttempt(t, transaction, jobID)

			finish := "clock_timestamp()"
			if test.late {
				finish = "lease_expires_at"
			}

			_, err := transaction.Exec(t.Context(),
				"UPDATE job_attempts SET finished_at = "+finish+", "+test.assignments+" WHERE job_id = $1", jobID)
			requireJobSQLState(t, err, "23514")
		})
	}
}

func TestJobFailureSchemaRejectsWrongJobClasses(t *testing.T) {
	t.Parallel()

	for _, assignment := range []string{
		"job_state = 4, error_class = 3",
		"job_state = 6, error_class = 2",
		"job_state = 4, error_class = NULL",
		"job_state = 6, error_class = 32767",
	} {
		t.Run(assignment, func(t *testing.T) {
			t.Parallel()

			transaction := localeTransaction(t)
			jobID := insertIdentityJob(t, transaction)
			appendSchemaAttempt(t, transaction, jobID)
			_, err := transaction.Exec(t.Context(),
				"UPDATE jobs SET finished_at = clock_timestamp(), updated_at = clock_timestamp(), "+
					"lease_owner = NULL, lease_expires_at = NULL, "+assignment+" WHERE id = $1", jobID)
			requireJobSQLState(t, err, "23514")
		})
	}
}
