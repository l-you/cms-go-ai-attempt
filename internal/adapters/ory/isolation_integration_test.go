//go:build integration

package ory_test

import (
	"net/url"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func (fixture *oryFixture) assertDatabaseIsolation(t *testing.T) {
	t.Helper()

	database := fixture.database
	oryConnection, err := pgx.Connect(t.Context(), database.oryURL)
	require.NoError(t, err)

	defer func() { assert.NoError(t, oryConnection.Close(t.Context())) }()

	var role, name string

	err = oryConnection.QueryRow(t.Context(), "SELECT current_user, current_database()").Scan(&role, &name)
	require.NoError(t, err)
	assert.Equal(t, database.oryRole, role)
	assert.Equal(t, database.name, name)

	var apiCanConnect bool

	err = database.admin.QueryRow(t.Context(), "SELECT has_database_privilege($1, $2, 'CONNECT')",
		database.apiRole, database.name).Scan(&apiCanConnect)
	require.NoError(t, err)
	assert.False(t, apiCanConnect)

	apiConnection, err := pgx.Connect(t.Context(), database.apiURL)
	require.NoError(t, err)

	defer func() { assert.NoError(t, apiConnection.Close(t.Context())) }()

	var rows int

	err = apiConnection.QueryRow(t.Context(), "SELECT count(*) FROM public.cms_users").Scan(&rows)
	require.NoError(t, err)
	_, err = apiConnection.Exec(t.Context(), "CREATE TABLE public.forbidden_fixture (id integer PRIMARY KEY)")
	require.Error(t, err)

	var databaseError *pgconn.PgError

	require.ErrorAs(t, err, &databaseError)
	assert.Equal(t, "42501", databaseError.Code)
}

func (database fixtureDatabase) assertCrossDatabaseDenial(t *testing.T) {
	t.Helper()

	parsed, err := url.Parse(database.oryURL)
	require.NoError(t, err)

	parsed.Path = "/cms"
	connection, err := pgx.Connect(t.Context(), parsed.String())
	require.NoError(t, err)

	defer func() { assert.NoError(t, connection.Close(t.Context())) }()

	_, err = connection.Exec(t.Context(), "SELECT id FROM public.cms_users LIMIT 1")
	require.Error(t, err)

	var databaseError *pgconn.PgError

	require.ErrorAs(t, err, &databaseError)
	assert.Equal(t, "42501", databaseError.Code)

	parsed, err = url.Parse(database.apiURL)
	require.NoError(t, err)

	parsed.Path = "/" + database.name

	forbidden, err := pgx.Connect(t.Context(), parsed.String())
	if forbidden != nil {
		require.NoError(t, forbidden.Close(t.Context()))
	}

	require.Error(t, err)
	require.ErrorAs(t, err, &databaseError)
	assert.Equal(t, "42501", databaseError.Code)
}
