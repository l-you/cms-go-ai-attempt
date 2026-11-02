//go:build integration

package postgres_test

import (
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"
)

func TestJobSchemaPriorAttemptMustClose(t *testing.T) {
	t.Parallel()

	transaction := localeTransaction(t)
	jobID := insertIdentityJob(t, transaction)
	appendSchemaAttempt(t, transaction, jobID)
	_, err := transaction.Exec(t.Context(), "SET CONSTRAINTS ALL IMMEDIATE")
	require.NoError(t, err)
	_, err = transaction.Exec(t.Context(), "SET CONSTRAINTS ALL DEFERRED")
	require.NoError(t, err)
	appendSchemaAttempt(t, transaction, jobID)
	_, err = transaction.Exec(t.Context(), "SET CONSTRAINTS ALL IMMEDIATE")
	requireJobSQLState(t, err, "23514")
}

// appendSchemaAttempt intentionally changes an owned fixture without using a future claim API.
func appendSchemaAttempt(t *testing.T, transaction pgx.Tx, jobID string) {
	t.Helper()

	_, err := transaction.Exec(t.Context(),
		"UPDATE jobs SET job_state = 2, attempt_count = attempt_count + 1, lease_owner = uuidv7(), "+
			"updated_at = clock_timestamp(), lease_expires_at = clock_timestamp() + interval '30 seconds' "+
			"WHERE id = $1", jobID)
	require.NoError(t, err)
	_, err = transaction.Exec(t.Context(),
		"INSERT INTO job_attempts (job_id, attempt_number, lease_owner, started_at, lease_expires_at) "+
			"SELECT id, attempt_count, lease_owner, updated_at, lease_expires_at FROM jobs WHERE id = $1", jobID)
	require.NoError(t, err)
}

func TestJobSchemaClosedAttemptIsImmutable(t *testing.T) {
	t.Parallel()

	transaction := localeTransaction(t)
	jobID := insertIdentityJob(t, transaction)
	appendSchemaAttempt(t, transaction, jobID)
	finishSchemaAttempt(t, transaction, jobID)
	_, err := transaction.Exec(t.Context(),
		"UPDATE job_attempts SET provider_request_id = 'safe-request' WHERE job_id = $1", jobID)
	requireJobSQLState(t, err, "23514")
}

func TestJobSchemaAttemptDeletionBoundary(t *testing.T) {
	t.Parallel()

	for _, aggregate := range []bool{false, true} {
		name := "retained attempt"
		if aggregate {
			name = "administrative aggregate"
		}

		t.Run(name, func(t *testing.T) {
			t.Parallel()

			transaction := localeTransaction(t)
			jobID := insertIdentityJob(t, transaction)
			appendSchemaAttempt(t, transaction, jobID)
			finishSchemaAttempt(t, transaction, jobID)

			if !aggregate {
				_, err := transaction.Exec(t.Context(), "DELETE FROM job_attempts WHERE job_id = $1", jobID)
				requireJobSQLState(t, err, "23514")

				return
			}

			_, err := transaction.Exec(t.Context(), "DELETE FROM jobs WHERE id = $1", jobID)
			require.NoError(t, err)
			_, err = transaction.Exec(t.Context(), "SET CONSTRAINTS ALL IMMEDIATE")
			require.NoError(t, err)

			var remaining int

			err = transaction.QueryRow(t.Context(),
				"SELECT count(*) FROM job_attempts WHERE job_id = $1", jobID).Scan(&remaining)
			require.NoError(t, err)
			require.Zero(t, remaining)
		})
	}
}

func TestJobSchemaDeactivationPayload(t *testing.T) {
	t.Parallel()

	transaction := localeTransaction(t)
	_, err := transaction.Exec(t.Context(),
		"INSERT INTO jobs (id, job_kind, semantic_key, payload) "+
			"SELECT uuidv7(), 10, external_id::text, jsonb_build_object('identityId', external_id::text) "+
			"FROM (SELECT uuidv7() AS external_id) AS owned")
	require.NoError(t, err)
	_, err = transaction.Exec(t.Context(), "SET CONSTRAINTS ALL IMMEDIATE")
	require.NoError(t, err)
}

func finishSchemaAttempt(t *testing.T, transaction pgx.Tx, jobID string) {
	t.Helper()

	_, err := transaction.Exec(t.Context(),
		"WITH completed AS (UPDATE job_attempts SET outcome = 3, finished_at = clock_timestamp() "+
			"WHERE job_id = $1 RETURNING finished_at) "+
			"UPDATE jobs SET job_state = 3, finished_at = completed.finished_at, updated_at = completed.finished_at, "+
			"lease_owner = NULL, lease_expires_at = NULL FROM completed WHERE id = $1", jobID)
	require.NoError(t, err)
	_, err = transaction.Exec(t.Context(), "SET CONSTRAINTS ALL IMMEDIATE")
	require.NoError(t, err)
}
