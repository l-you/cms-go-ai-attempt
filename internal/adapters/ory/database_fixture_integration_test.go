//go:build integration

package ory_test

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

const fixtureCleanupTimeout = 5 * time.Second

type fixtureDatabase struct {
	admin   *pgx.Conn
	oryURL  string
	apiURL  string
	oryRole string
	apiRole string
	name    string
}

func createFixtureDatabase(t *testing.T) fixtureDatabase {
	t.Helper()

	address := os.Getenv("CMS_TEST_DATABASE_URL")
	require.NoError(t, load.ValidateLocalDatabase(address), "only the explicit local cms database is allowed")
	admin, err := pgx.Connect(t.Context(), address)
	require.NoError(t, err)
	t.Cleanup(func() {
		ctx, cancel := cleanupContext(t)
		defer cancel()

		assert.NoError(t, admin.Close(ctx))
	})

	oryRole, oryPassword := createFixtureRole(t, admin, "ory_fixture_")
	apiRole, apiPassword := createFixtureRole(t, admin, "api_fixture_")
	databaseName := oryRole + "_db"
	_, err = admin.Exec(t.Context(), "CREATE DATABASE "+pgx.Identifier{databaseName}.Sanitize()+
		" OWNER "+pgx.Identifier{oryRole}.Sanitize()+" TEMPLATE template0")
	require.NoError(t, err)
	t.Cleanup(func() {
		ctx, cancel := cleanupContext(t)
		defer cancel()

		_, dropErr := admin.Exec(ctx, "DROP DATABASE "+pgx.Identifier{databaseName}.Sanitize()+" WITH (FORCE)")
		assert.NoError(t, dropErr)
	})

	_, err = admin.Exec(t.Context(), "REVOKE ALL ON DATABASE "+pgx.Identifier{databaseName}.Sanitize()+" FROM PUBLIC")
	require.NoError(t, err)
	grantFixtureReadAccess(t, admin, apiRole)

	return fixtureDatabase{
		admin: admin, oryURL: fixtureDatabaseURL(t, address, databaseName, oryRole, oryPassword),
		apiURL:  fixtureDatabaseURL(t, address, "cms", apiRole, apiPassword),
		oryRole: oryRole, apiRole: apiRole, name: databaseName,
	}
}

func createFixtureRole(t *testing.T, admin *pgx.Conn, prefix string) (string, string) {
	t.Helper()

	const suffixLength = 12

	name := prefix + strings.ToLower(rand.Text()[:suffixLength])
	password := rand.Text() + rand.Text()
	_, err := admin.Exec(t.Context(), "CREATE ROLE "+pgx.Identifier{name}.Sanitize()+
		" LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOINHERIT NOREPLICATION PASSWORD '"+password+"'")
	require.NoError(t, err)
	t.Cleanup(func() {
		ctx, cancel := cleanupContext(t)
		defer cancel()

		unlock := fixtureCatalogLock(ctx, t, admin)
		defer unlock()

		_, cleanupErr := admin.Exec(ctx, "DROP OWNED BY "+pgx.Identifier{name}.Sanitize())
		assert.NoError(t, cleanupErr)
		_, cleanupErr = admin.Exec(ctx, "DROP ROLE "+pgx.Identifier{name}.Sanitize())
		assert.NoError(t, cleanupErr)
	})

	return name, password
}

func fixtureDatabaseURL(t *testing.T, original, name, role, password string) string {
	t.Helper()

	parsed, err := url.Parse(original)
	require.NoError(t, err)

	parsed.Path = "/" + name
	parsed.User = url.UserPassword(role, password)

	return parsed.String()
}

func cleanupContext(t *testing.T) (context.Context, context.CancelFunc) {
	t.Helper()

	return context.WithTimeout(context.WithoutCancel(t.Context()), fixtureCleanupTimeout)
}

func grantFixtureReadAccess(t *testing.T, admin *pgx.Conn, role string) {
	t.Helper()

	unlock := fixtureCatalogLock(t.Context(), t, admin)
	defer unlock()

	_, err := admin.Exec(t.Context(), "GRANT USAGE ON SCHEMA atlas_schema_revisions TO "+
		pgx.Identifier{role}.Sanitize())
	require.NoError(t, err)
	_, err = admin.Exec(t.Context(), "GRANT SELECT ON atlas_schema_revisions.atlas_schema_revisions TO "+
		pgx.Identifier{role}.Sanitize())
	require.NoError(t, err)

	_, err = admin.Exec(t.Context(), "GRANT USAGE ON SCHEMA public TO "+pgx.Identifier{role}.Sanitize())
	require.NoError(t, err)
	_, err = admin.Exec(t.Context(), "GRANT SELECT ON public.locales, public.cms_users TO "+
		pgx.Identifier{role}.Sanitize())
	require.NoError(t, err)
}

func fixtureCatalogLock(parent context.Context, t *testing.T, admin *pgx.Conn) func() {
	t.Helper()

	ctx, cancel := context.WithTimeout(parent, fixtureCleanupTimeout)
	defer cancel()

	_, err := admin.Exec(ctx, "SELECT pg_advisory_lock(763002, 2)")
	require.NoError(t, err)

	return func() {
		cleanup, stop := context.WithTimeout(context.WithoutCancel(parent), fixtureCleanupTimeout)
		defer stop()

		_, unlockErr := admin.Exec(cleanup, "SELECT pg_advisory_unlock(763002, 2)")
		assert.NoError(t, unlockErr)
	}
}
