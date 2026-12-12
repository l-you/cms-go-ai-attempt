//go:build integration

package postgres_test

import (
	"crypto/rand"
	"strings"
	"testing"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestJobSchemaTypedPayload(t *testing.T) {
	t.Parallel()

	tests := []struct{ name, change string }{
		{name: "unknown kind", change: "job_kind = 13"},
		{name: "unsupported kind", change: "job_kind = 1"},
		{name: "unknown state", change: "job_state = 7"},
		{name: "wrong payload type", change: "payload = '[]'::jsonb"},
		{name: "extra field", change: "payload = payload || '{\"extra\":true}'::jsonb"},
		{name: "missing email", change: "payload = payload - 'email'"},
		{name: "string role", change: "payload = jsonb_set(payload, '{role}', '\"2\"'::jsonb)"},
		{name: "decimal role", change: "payload = jsonb_set(payload, '{role}', '2.0'::jsonb)"},
		{name: "unknown role", change: "payload = jsonb_set(payload, '{role}', '3'::jsonb)"},
		{name: "wrong command UUID", change: "payload = jsonb_set(payload, '{commandId}', '\"invalid\"'::jsonb)"},
		{name: "wrong semantic key", change: "semantic_key = 'unrelated'"},
		{name: "lease without claim", change: "lease_owner = uuidv7()"},
		{name: "negative attempt", change: "attempt_count = -1"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			transaction := localeTransaction(t)
			jobID := insertIdentityJob(t, transaction)
			columns := []string{"job_kind", "job_state", "semantic_key", "payload", "lease_owner", "attempt_count"}
			values := append([]string(nil), columns...)
			column, expression, found := strings.Cut(test.change, " = ")
			require.True(t, found)

			for index, name := range columns {
				if name == column {
					values[index] = expression
				}
			}

			_, err := transaction.Exec(t.Context(), "INSERT INTO jobs (id, "+strings.Join(columns, ",")+") "+
				"SELECT uuidv7(), "+strings.Join(values, ",")+" FROM jobs WHERE id = $1", jobID)
			requireJobSQLState(t, err, "23514")
		})
	}
}

func TestJobSchemaSemanticDedupAndImmutablePayload(t *testing.T) {
	t.Parallel()

	t.Run("duplicate active", func(t *testing.T) {
		t.Parallel()

		transaction := localeTransaction(t)
		jobID := insertIdentityJob(t, transaction)
		_, err := transaction.Exec(t.Context(),
			"INSERT INTO jobs (id, job_kind, semantic_key, payload) "+
				"SELECT uuidv7(), job_kind, semantic_key, payload FROM jobs WHERE id = $1", jobID)
		requireJobSQLState(t, err, "23505")
	})

	t.Run("immutable command", func(t *testing.T) {
		t.Parallel()

		transaction := localeTransaction(t)
		jobID := insertIdentityJob(t, transaction)
		_, err := transaction.Exec(t.Context(),
			"UPDATE jobs SET payload = jsonb_set(payload, '{role}', '1'::jsonb) WHERE id = $1", jobID)
		requireJobSQLState(t, err, "23514")
	})
}

func insertIdentityJob(t *testing.T, transaction sqlgen.DBTX) string {
	t.Helper()

	email := strings.ToLower(rand.Text()) + "@example.test"

	var jobID string

	err := transaction.QueryRow(t.Context(),
		"INSERT INTO jobs (id, job_kind, semantic_key, payload) "+
			"VALUES (uuidv7(), 9, $1, jsonb_build_object('commandId', uuidv7()::text, 'email', $1::text, 'role', 2)) "+
			"RETURNING id::text", email).Scan(&jobID)
	require.NoError(t, err)

	return jobID
}

func requireJobSQLState(t *testing.T, err error, code string) {
	t.Helper()
	require.Error(t, err)

	var databaseError *pgconn.PgError

	require.ErrorAs(t, err, &databaseError)
	assert.Equal(t, code, databaseError.Code)
}

func TestJobSchemaNullCannotBypassLease(t *testing.T) {
	t.Parallel()

	transaction := localeTransaction(t)
	jobID := insertIdentityJob(t, transaction)
	_, err := transaction.Exec(t.Context(),
		"UPDATE jobs SET job_state = 2, attempt_count = 1, lease_owner = uuidv7(), lease_expires_at = NULL "+
			"WHERE id = $1", jobID)
	requireJobSQLState(t, err, "23514")
}
