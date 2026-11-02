//go:build integration

package ory_test

import (
	"context"
	"os"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func (fixture *oryFixture) createLocalMapping(t *testing.T, account fixtureAccount) string {
	t.Helper()

	fixture.lockLocalMappings(t)

	var userID string

	t.Cleanup(func() {
		cleanup, stop := cleanupContext(t)
		defer stop()

		// A fresh connection also cleans a committed INSERT whose original response was lost.
		connection, connectErr := pgx.Connect(cleanup, os.Getenv("CMS_TEST_DATABASE_URL"))
		require.NoError(t, connectErr)

		defer func() { assert.NoError(t, connection.Close(cleanup)) }()

		result, deleteErr := connection.Exec(cleanup, "DELETE FROM cms_users WHERE ory_identity_id = $1", account.id)
		assert.NoError(t, deleteErr)
		assert.LessOrEqual(t, result.RowsAffected(), int64(1), "only the owned mapping may be removed")

		if userID != "" {
			assert.EqualValues(t, 1, result.RowsAffected())
		}
	})

	// PostgreSQL generates only this synthetic fixture ID; production writes require application UUIDv7.
	err := fixture.database.admin.QueryRow(t.Context(),
		"INSERT INTO cms_users (id, ory_identity_id, email, user_role, active) "+
			"VALUES (uuidv7(), $1, $2, 2, true) RETURNING id::text", account.id, account.email).Scan(&userID)
	require.NoError(t, err)

	return userID
}

func (fixture *oryFixture) lockLocalMappings(t *testing.T) {
	t.Helper()

	// Match the existing destructive PostgreSQL fixture lock without holding a transaction over HTTP.
	ctx, cancel := context.WithTimeout(t.Context(), fixtureCleanupTimeout)
	defer cancel()

	_, err := fixture.database.admin.Exec(ctx, "SELECT pg_advisory_lock(763002, 1)")
	require.NoError(t, err)
	t.Cleanup(func() {
		cleanup, stop := cleanupContext(t)
		defer stop()

		_, unlockErr := fixture.database.admin.Exec(cleanup, "SELECT pg_advisory_unlock(763002, 1)")
		assert.NoError(t, unlockErr)
	})
}
