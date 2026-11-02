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

func workerFixtureConnection(t *testing.T, address string) *pgx.Conn {
	t.Helper()

	connection, err := pgx.Connect(t.Context(), address)
	require.NoError(t, err)
	t.Cleanup(func() {
		ctx, cancel := cleanupContext(t)
		defer cancel()

		assert.NoError(t, connection.Close(ctx))
	})

	return connection
}

func TestIdentityWorkerRoleRejectsUnrelatedPrivileges(t *testing.T) {
	t.Parallel()

	database := createFixtureDatabase(t)
	address := privateWorkerFixtureURL(t)
	parsed, err := url.Parse(address)
	require.NoError(t, err)

	worker := parsed.User.Username()
	for _, test := range []struct{ name, statement string }{
		{"new commands", "INSERT INTO public.jobs DEFAULT VALUES"},
		{"delete commands", "DELETE FROM public.jobs WHERE false"},
		{"immutable command", "UPDATE public.jobs SET payload = '{}'::jsonb WHERE false"},
		{"change kind", "UPDATE public.jobs SET job_kind = 10 WHERE false"},
		{"change retained owner", "UPDATE public.job_attempts SET lease_owner = uuidv7() WHERE false"},
		{"delete history", "DELETE FROM public.job_attempts WHERE false"},
		{"change authority", "UPDATE public.cms_users SET user_role = 1 WHERE false"},
		{"reactivate authority", "UPDATE public.cms_users SET active = true WHERE false"},
		{"delete authority", "DELETE FROM public.cms_users WHERE false"},
		{"read unrelated PII", "SELECT email FROM public.cms_users WHERE false"},
		{"read unrelated content", "SELECT * FROM public.locales WHERE false"},
		{"read password catalog", "SELECT rolpassword FROM pg_catalog.pg_authid WHERE false"},
		{"forge schema readiness", "UPDATE atlas_schema_revisions.atlas_schema_revisions SET applied = 0 WHERE false"},
		{"persistent table DDL", "CREATE TABLE public.worker_forbidden (id integer)"},
		{"schema DDL", "CREATE SCHEMA worker_forbidden"},
		{"disable invariants", "ALTER TABLE public.jobs DISABLE TRIGGER ALL"},
		{"elevate itself", "ALTER ROLE " + pgx.Identifier{worker}.Sanitize() + " SUPERUSER"},
		{"create roles", "CREATE ROLE " + pgx.Identifier{worker + "_child"}.Sanitize()},
		{"assume owner", "SET LOCAL ROLE " + pgx.Identifier{database.admin.Config().User}.Sanitize()},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			connection := workerFixtureConnection(t, address)
			transaction, beginErr := connection.Begin(t.Context())

			require.NoError(t, beginErr)
			defer rollbackWorkerGrant(t, transaction)

			_, deniedErr := transaction.Exec(t.Context(), test.statement)

			var denied *pgconn.PgError

			require.ErrorAs(t, deniedErr, &denied)
			assert.Equal(t, "42501", denied.Code)
		})
	}
}

func TestIdentityWorkerRoleHasNoAdministrativeAuthorityOrOryAccess(t *testing.T) {
	t.Parallel()

	database := createFixtureDatabase(t)
	address := privateWorkerFixtureURL(t)
	connection := workerFixtureConnection(t, address)

	var (
		name                                                                       string
		login, super, createDB, createRole, inherit, replicate, bypass, membership bool
	)

	err := connection.QueryRow(t.Context(),
		"SELECT rolname, rolcanlogin, rolsuper, rolcreatedb, rolcreaterole, rolinherit, rolreplication, rolbypassrls, "+
			"EXISTS (SELECT 1 FROM pg_auth_members WHERE member = pg_roles.oid) "+
			"FROM pg_roles WHERE rolname = current_user").
		Scan(&name, &login, &super, &createDB, &createRole, &inherit, &replicate, &bypass, &membership)
	require.NoError(t, err)
	assert.Contains(t, name, "worker_fixture_")
	assert.True(t, login)
	assert.False(t, super)
	assert.False(t, createDB)
	assert.False(t, createRole)
	assert.False(t, inherit)
	assert.False(t, replicate)
	assert.False(t, bypass)
	assert.False(t, membership)

	parsed, err := url.Parse(address)
	require.NoError(t, err)

	parsed.Path = "/" + database.name

	foreign, err := pgx.Connect(t.Context(), parsed.String())
	if foreign != nil {
		t.Cleanup(func() {
			ctx, cancel := cleanupContext(t)
			defer cancel()

			assert.NoError(t, foreign.Close(ctx))
		})
	}

	var denied *pgconn.PgError

	require.ErrorAs(t, err, &denied)
	assert.Equal(t, "42501", denied.Code)
}
