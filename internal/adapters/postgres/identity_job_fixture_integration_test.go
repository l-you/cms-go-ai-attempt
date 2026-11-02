//go:build integration

package postgres_test

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func committedDeactivationJob(t *testing.T, connection *pgx.Conn) (string, string) {
	t.Helper()

	var identityID string

	err := connection.QueryRow(t.Context(), "SELECT gen_random_uuid()::text").Scan(&identityID)
	require.NoError(t, err)

	jobID := identityJobFixtureID(t, connection)
	_, err = connection.Exec(t.Context(),
		"INSERT INTO jobs (id, job_kind, semantic_key, payload) "+
			"VALUES ($1, 10, $2, jsonb_build_object('identityId', $2::text))", jobID, identityID)
	require.NoError(t, err)

	return jobID, identityID
}

func identityJobFixtureID(t *testing.T, connection *pgx.Conn) string {
	t.Helper()

	var jobID string

	err := connection.QueryRow(t.Context(), "SELECT uuidv7()::text").Scan(&jobID)
	require.NoError(t, err)
	t.Cleanup(func() {
		cleanup, stop := context.WithTimeout(context.WithoutCancel(t.Context()), time.Second)
		defer stop()

		_, deleteErr := connection.Exec(cleanup, "DELETE FROM jobs WHERE id = $1", jobID)
		assert.NoError(t, deleteErr)
	})

	return jobID
}
