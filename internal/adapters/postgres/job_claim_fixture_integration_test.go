//go:build integration

package postgres_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/load"
)

func committedIdentityJob(t *testing.T) (*pgx.Conn, string) {
	t.Helper()
	require.NoError(t, load.ValidateLocalDatabase(os.Getenv("CMS_TEST_DATABASE_URL")))

	connection := localeConnection(t)

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	_, err := connection.Exec(ctx, "SELECT pg_advisory_lock(763002, 1)")
	require.NoError(t, err)
	t.Cleanup(func() {
		cleanup, stop := context.WithTimeout(context.WithoutCancel(t.Context()), time.Second)
		defer stop()

		_, unlockErr := connection.Exec(cleanup, "SELECT pg_advisory_unlock(763002, 1)")
		assert.NoError(t, unlockErr)
	})

	jobID := insertIdentityJob(t, connection)
	t.Cleanup(func() {
		cleanup, stop := context.WithTimeout(context.WithoutCancel(t.Context()), time.Second)
		defer stop()

		result, deleteErr := connection.Exec(cleanup, "DELETE FROM jobs WHERE id = $1", jobID)
		assert.NoError(t, deleteErr)
		assert.EqualValues(t, 1, result.RowsAffected())
	})

	return connection, jobID
}
