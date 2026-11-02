//go:build integration

package ory_test

import (
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/load"
)

func privateWorkerFixtureURL(t *testing.T) string {
	t.Helper()

	address := os.Getenv("CMS_TEST_DATABASE_URL")
	require.NoError(t, load.ValidateLocalDatabase(address))
	admin, err := pgx.Connect(t.Context(), address)
	require.NoError(t, err)
	t.Cleanup(func() {
		ctx, cancel := cleanupContext(t)
		defer cancel()

		assert.NoError(t, admin.Close(ctx))
	})

	role, password := createFixtureRole(t, admin, "worker_fixture_")
	grantPrivateWorkerFixture(t, admin, role)

	return fixtureDatabaseURL(t, address, "cms", role, password)
}

func grantPrivateWorkerFixture(t *testing.T, admin *pgx.Conn, role string) {
	t.Helper()

	template, err := os.ReadFile("../../../db/roles/identity-worker.sql")
	require.NoError(t, err)
	require.Contains(t, string(template), `:"worker_role"`)
	statement := strings.ReplaceAll(string(template), `:"worker_role"`, pgx.Identifier{role}.Sanitize())

	unlock := fixtureCatalogLock(t.Context(), t, admin)
	defer unlock()

	transaction, err := admin.Begin(t.Context())

	require.NoError(t, err)
	defer rollbackWorkerGrant(t, transaction)

	_, err = transaction.Exec(t.Context(), statement)
	require.NoError(t, err)
	require.NoError(t, transaction.Commit(t.Context()))
}

func rollbackWorkerGrant(t *testing.T, transaction pgx.Tx) {
	t.Helper()

	ctx, cancel := cleanupContext(t)
	defer cancel()

	err := transaction.Rollback(ctx)
	if err != nil {
		assert.ErrorIs(t, err, pgx.ErrTxClosed)
	}
}
