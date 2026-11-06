//go:build integration

package ory_test

import (
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/identity"
)

func TestAPIProtectedActiveSQLCancellation(t *testing.T) {
	t.Parallel()

	for _, disconnect := range []bool{true, false} {
		name := "operation-deadline"
		if disconnect {
			name = "client-disconnect"
		}

		t.Run(name, func(t *testing.T) {
			t.Parallel()

			native := startOryFixture(t)
			account := native.createPasswordIdentity(t)
			authenticated := native.loginNative(t, account)
			fixture, _ := isolateProvisionCMS(t, native)
			userID := insertIsolatedMapping(t, fixture, account, identity.Editor)
			slowMappingPolicy(t, fixture)
			endpoint, _ := startProvisionAPIProcess(t, fixture, cancellationSettings(disconnect)...)

			request, cancel := cancellableAPIViewer(t, endpoint, authenticated.token)
			defer cancel()

			completed := beginAPIRequest(request)

			require.Eventually(t, func() bool { return apiMappingRunning(t, fixture, true) },
				fixtureCleanupTimeout, fixturePollInterval, "production mapping query did not reach pg_sleep")

			if disconnect {
				cancel()
			}

			assertAPIRequestCompleted(t, completed, disconnect)
			require.Eventually(t, func() bool { return !apiMappingRunning(t, fixture, false) },
				cancellationObservationBudget(disconnect), fixturePollInterval,
				"API cancellation left the PostgreSQL backend executing the user lookup")

			_, err := fixture.database.admin.Exec(t.Context(), "ALTER TABLE public.cms_users DISABLE ROW LEVEL SECURITY")
			require.NoError(t, err)
			assertNativeAPIViewer(t, endpoint, authenticated.token, userID, "EDITOR")
		})
	}
}

func slowMappingPolicy(t *testing.T, fixture *oryFixture) {
	t.Helper()

	// Only the isolated fixture database gets this invoker policy.
	_, err := fixture.database.admin.Exec(t.Context(), `
CREATE FUNCTION public.fixture_slow_mapping() RETURNS boolean LANGUAGE plpgsql VOLATILE
SET search_path TO pg_catalog AS $$
BEGIN
	PERFORM pg_sleep(30);
	RETURN true;
END;
$$;
ALTER TABLE public.cms_users ENABLE ROW LEVEL SECURITY;
CREATE POLICY fixture_slow_mapping ON public.cms_users FOR SELECT TO `+
		pgx.Identifier{fixture.database.apiRole}.Sanitize()+" USING (public.fixture_slow_mapping());")
	require.NoError(t, err)
}

func apiMappingRunning(t *testing.T, fixture *oryFixture, sleepingOnly bool) bool {
	t.Helper()

	var running bool

	err := fixture.database.admin.QueryRow(t.Context(),
		"SELECT EXISTS (SELECT 1 FROM pg_stat_activity WHERE datname = current_database() "+
			"AND usename = $1 AND application_name = 'cms-api' "+
			"AND state = 'active' AND query LIKE '%cms_users%' AND (NOT $2::boolean OR wait_event = 'PgSleep'))",
		fixture.database.apiRole, sleepingOnly).Scan(&running)
	require.NoError(t, err)

	return running
}
