//go:build integration

package postgres_test

import (
	"net/http"
	"net/http/httptest"
	"os"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres"
	"github.com/RevoTale/cms-go/internal/transport"
)

func TestHealthSchemaVersionFromFiles(t *testing.T) {
	t.Parallel()

	entries, err := os.ReadDir("../../../db/migrations")
	require.NoError(t, err)

	names := make([]string, 0, len(entries))

	for _, entry := range entries {
		if strings.HasSuffix(entry.Name(), ".sql") {
			names = append(names, entry.Name())
		}
	}

	require.NotEmpty(t, names)
	sort.Strings(names)
	version, _, found := strings.Cut(names[len(names)-1], "_")
	require.True(t, found)
	assert.Equal(t, postgres.SchemaVersion, version, "update compiled schema version when adding a migration")
}

func TestHealthSchemaReady(t *testing.T) {
	t.Parallel()

	probe := postgres.NewReadiness(localeConnection(t))
	require.NoError(t, probe.Ready(t.Context()))
	assert.Equal(t, http.StatusOK, readinessHTTPStatus(t, probe))
}

func TestHealthSchemaMismatch(t *testing.T) {
	t.Parallel()

	for _, statement := range []string{
		"DELETE FROM atlas_schema_revisions.atlas_schema_revisions",
		`UPDATE atlas_schema_revisions.atlas_schema_revisions SET version = '0'
 WHERE version = (SELECT max(version) FROM atlas_schema_revisions.atlas_schema_revisions)`,
		"UPDATE atlas_schema_revisions.atlas_schema_revisions SET applied = 0",
		"UPDATE atlas_schema_revisions.atlas_schema_revisions SET error = 'fixture diagnostic'",
	} {
		transaction := localeTransaction(t)
		_, err := transaction.Exec(t.Context(), statement)
		require.NoError(t, err)
		err = postgres.NewReadiness(transaction).Ready(t.Context())
		require.Error(t, err)
		require.EqualError(t, err, "database schema is not ready")
		assert.Equal(t, http.StatusServiceUnavailable, readinessHTTPStatus(t, postgres.NewReadiness(transaction)))
		require.NoError(t, transaction.Rollback(t.Context()))
	}
}

func TestHealthNoErrorRepresentations(t *testing.T) {
	t.Parallel()

	for _, statement := range []string{
		"UPDATE atlas_schema_revisions.atlas_schema_revisions SET error = NULL",
		"UPDATE atlas_schema_revisions.atlas_schema_revisions SET error = ''",
	} {
		transaction := localeTransaction(t)
		_, err := transaction.Exec(t.Context(), statement)
		require.NoError(t, err)
		require.NoError(t, postgres.NewReadiness(transaction).Ready(t.Context()))
		require.NoError(t, transaction.Rollback(t.Context()))
	}
}

func TestHealthBackendLoss(t *testing.T) {
	t.Parallel()

	connection := localeConnection(t)
	probe := postgres.NewReadiness(connection)
	require.NoError(t, probe.Ready(t.Context()))
	observer := localeConnection(t)

	var terminated bool

	err := observer.QueryRow(t.Context(), "SELECT pg_terminate_backend($1::integer)",
		int64(connection.PgConn().PID())).Scan(&terminated)
	require.NoError(t, err)
	require.True(t, terminated, "terminate only the session created and owned by this test")
	require.Error(t, probe.Ready(t.Context()))
	assert.Equal(t, http.StatusServiceUnavailable, readinessHTTPStatus(t, probe))
}

func readinessHTTPStatus(t *testing.T, probe *postgres.Readiness) int {
	t.Helper()

	request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/health/ready", nil)
	response := httptest.NewRecorder()
	transport.NewHealth(probe, time.Second).ServeHTTP(response, request)
	assert.NotEmpty(t, response.Header().Get("X-Request-ID"))
	assert.NotContains(t, response.Body.String(), "fixture diagnostic")

	return response.Code
}
