//go:build integration

package ory_test

import (
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres"
)

func TestIdentityWorkerStartupAcceptsRestrictedRoleAndRejectsOwnerAPI(t *testing.T) {
	t.Parallel()

	database := createFixtureDatabase(t)
	worker := workerFixtureConnection(t, privateWorkerFixtureURL(t))
	require.NoError(t, postgres.NewIdentityWorkerReadiness(worker).Ready(t.Context()))
	require.Error(t, postgres.NewIdentityWorkerReadiness(database.admin).Ready(t.Context()))
	api := workerFixtureConnection(t, database.apiURL)
	require.Error(t, postgres.NewIdentityWorkerReadiness(api).Ready(t.Context()))
}

func TestIdentityWorkerStartupRejectsChangedCapabilities(t *testing.T) {
	t.Parallel()

	for _, test := range []struct{ name, statement string }{
		{"payload update", "GRANT UPDATE (payload) ON public.jobs TO "},
		{"user PII read", "GRANT SELECT (email) ON public.cms_users TO "},
		{"delegate table read", "GRANT SELECT ON public.jobs TO "},
		{"function missing", "REVOKE EXECUTE ON FUNCTION public.fail_owned_job(uuid,uuid,smallint,integer,smallint) FROM "},
		{"mapping insert missing", "REVOKE INSERT (user_role) ON public.cms_users FROM "},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			database := createFixtureDatabase(t)
			worker := workerFixtureConnection(t, privateWorkerFixtureURL(t))
			probe := postgres.NewIdentityWorkerReadiness(worker)
			require.NoError(t, probe.Ready(t.Context()))

			statement := test.statement + pgx.Identifier{worker.Config().User}.Sanitize()

			if test.name == "delegate table read" {
				statement += " WITH GRANT OPTION"
			}

			unlock := fixtureCatalogLock(t.Context(), t, database.admin)
			_, err := database.admin.Exec(t.Context(), statement)

			unlock()
			require.NoError(t, err)
			require.Error(t, probe.Ready(t.Context()))
		})
	}
}

func TestIdentityWorkerStartupRejectsOwnedSchema(t *testing.T) {
	t.Parallel()

	database := createFixtureDatabase(t)
	worker := workerFixtureConnection(t, privateWorkerFixtureURL(t))
	require.NoError(t, postgres.NewIdentityWorkerReadiness(worker).Ready(t.Context()))
	_, err := database.admin.Exec(t.Context(),
		"CREATE SCHEMA "+pgx.Identifier{worker.Config().User + "_owned"}.Sanitize()+
			" AUTHORIZATION "+pgx.Identifier{worker.Config().User}.Sanitize())
	require.NoError(t, err)
	err = postgres.NewIdentityWorkerReadiness(worker).Ready(t.Context())
	require.Error(t, err)
	assert.NotContains(t, err.Error(), worker.Config().User)
}

func TestIdentityWorkerStartupRejectsOwnerUsingWorkerIdentity(t *testing.T) {
	t.Parallel()

	for _, mode := range []string{"ROLE", "SESSION AUTHORIZATION"} {
		t.Run(mode, func(t *testing.T) {
			t.Parallel()

			database := createFixtureDatabase(t)
			worker := workerFixtureConnection(t, privateWorkerFixtureURL(t))
			transaction, err := database.admin.Begin(t.Context())
			require.NoError(t, err)

			defer rollbackWorkerGrant(t, transaction)

			_, err = transaction.Exec(t.Context(),
				"SET LOCAL "+mode+" "+pgx.Identifier{worker.Config().User}.Sanitize())
			require.NoError(t, err)
			err = postgres.NewIdentityWorkerReadiness(transaction).Ready(t.Context())
			require.Error(t, err, "administrative login credentials must not be accepted after identity switching")
		})
	}
}

func TestIdentityWorkerStartupRejectsDefinerCapability(t *testing.T) {
	t.Parallel()

	database := createFixtureDatabase(t)
	worker := workerFixtureConnection(t, privateWorkerFixtureURL(t))
	probe := postgres.NewIdentityWorkerReadiness(worker)
	require.NoError(t, probe.Ready(t.Context()))

	function := pgx.Identifier{"public", worker.Config().User + "_definer"}.Sanitize() + "()"

	unlock := fixtureCatalogLock(t.Context(), t, database.admin)
	defer unlock()

	transaction, err := database.admin.Begin(t.Context())
	require.NoError(t, err)

	defer rollbackWorkerGrant(t, transaction)

	_, err = transaction.Exec(t.Context(), "CREATE FUNCTION "+function+
		" RETURNS boolean LANGUAGE sql SECURITY DEFINER AS 'SELECT true';"+
		" REVOKE ALL ON FUNCTION "+function+" FROM PUBLIC;"+
		" GRANT EXECUTE ON FUNCTION "+function+" TO "+pgx.Identifier{worker.Config().User}.Sanitize())
	require.NoError(t, err)
	require.NoError(t, transaction.Commit(t.Context()))
	t.Cleanup(func() {
		ctx, cancel := cleanupContext(t)
		defer cancel()

		release := fixtureCatalogLock(ctx, t, database.admin)
		defer release()

		_, dropErr := database.admin.Exec(ctx, "DROP FUNCTION "+function)
		assert.NoError(t, dropErr)
	})
	require.Error(t, probe.Ready(t.Context()), "indirect elevated authority must prevent startup")
}
