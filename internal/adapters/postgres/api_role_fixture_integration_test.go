//go:build integration

package postgres_test

import (
	"context"
	"crypto/rand"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/load"
)

type apiRoleFixture struct {
	database      acceptanceDatabaseFixture
	administrator *pgx.Conn
	connection    *pgx.Conn
	role          string
	address       string
}

func (apiRoleFixture) String() string           { return "[owned API role]" }
func (fixture apiRoleFixture) GoString() string { return fixture.String() }

func newAPIRoleFixture(t *testing.T) apiRoleFixture {
	t.Helper()

	template, err := os.ReadFile("../../../db/roles/api.sql")
	require.NoError(t, err)

	return newSQLRoleFixture(t, string(template), `:"api_role"`)
}

func newSQLRoleFixture(t *testing.T, template, placeholder string) apiRoleFixture {
	t.Helper()

	base := os.Getenv("CMS_TEST_DATABASE_URL")
	require.NoError(t, load.ValidateLocalDatabase(base))
	administrator := localeConnection(t)
	role := "api_fixture_" + strings.ToLower(rand.Text()[:12])
	password := rand.Text() + rand.Text()
	_, err := administrator.Exec(t.Context(), "CREATE ROLE "+pgx.Identifier{role}.Sanitize()+
		" LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOINHERIT NOREPLICATION NOBYPASSRLS PASSWORD '"+password+"'")
	require.NoError(t, err)
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(t.Context()), 5*time.Second)
		defer cancel()

		_, dropError := administrator.Exec(ctx, "DROP ROLE "+pgx.Identifier{role}.Sanitize())
		assert.NoError(t, dropError)
	})

	// Register DB cleanup after role cleanup: DROP owned DB removes grants before DROP ROLE.
	database := newAcceptanceDatabaseFixture(t)
	require.Contains(t, template, placeholder)

	statement := strings.ReplaceAll(template, placeholder, pgx.Identifier{role}.Sanitize())
	transaction, err := database.connection.Begin(t.Context())
	require.NoError(t, err)

	defer rollbackProvisionWriter(t, transaction)

	_, err = transaction.Exec(t.Context(), statement)
	require.NoError(t, err)
	require.NoError(t, transaction.Commit(t.Context()))

	address, err := url.Parse(database.address)
	require.NoError(t, err)

	address.User = url.UserPassword(role, password)
	connection, err := pgx.Connect(t.Context(), address.String())
	require.NoError(t, err)
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(t.Context()), time.Second)
		defer cancel()

		assert.NoError(t, connection.Close(ctx))
	})

	return apiRoleFixture{
		database: database, administrator: administrator, connection: connection,
		role: role, address: address.String(),
	}
}

func apiRoleConnection(t *testing.T, address string) *pgx.Conn {
	t.Helper()

	connection, err := pgx.Connect(t.Context(), address)
	require.NoError(t, err)
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(t.Context()), time.Second)
		defer cancel()

		assert.NoError(t, connection.Close(ctx))
	})

	return connection
}
