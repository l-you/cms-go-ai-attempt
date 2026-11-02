//go:build integration

package ory_test

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAPIProtectedSQLCancellation(t *testing.T) {
	t.Parallel()

	for _, disconnect := range []bool{true, false} {
		name := "deadline"
		if disconnect {
			name = "disconnect"
		}

		t.Run(name, func(t *testing.T) {
			t.Parallel()

			fixture := startOryFixture(t)
			account := fixture.createPasswordIdentity(t)
			authenticated := fixture.loginNative(t, account)
			fixture.createLocalMapping(t, account)
			provider, calls := countingOry(t, fixture.publicURL)
			endpoint, _ := fixture.startAPIWithOrigin(t, provider.URL, cancellationSettings(disconnect)...)
			observer := observeAPIDatabase(t, fixture.database.apiURL)
			lockUserMapping(t, fixture.database.admin)

			request, cancel := cancellableAPIViewer(t, endpoint, authenticated.token)
			defer cancel()

			completed := beginAPIRequest(request)

			require.Eventually(t, func() bool { return blockedAPIUserLookup(t, observer, fixture.database.apiRole) },
				fixtureCleanupTimeout, fixturePollInterval, "actual mapping query never waited on the test lock")
			assert.EqualValues(t, 1, calls.Load(), "actual native session verification must precede SQL")

			if disconnect {
				cancel()
			}

			assertAPIRequestCompleted(t, completed, disconnect)
			require.Eventually(t, func() bool { return !blockedAPIUserLookup(t, observer, fixture.database.apiRole) },
				cancellationObservationBudget(disconnect), fixturePollInterval, "cancellation left SQL blocked before lock release")
			fixture.assertSessionLogsRedacted(t, account, authenticated)
		})
	}
}

func observeAPIDatabase(t *testing.T, address string) *pgx.Conn {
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

func lockUserMapping(t *testing.T, connection *pgx.Conn) {
	t.Helper()

	transaction, err := connection.Begin(t.Context())
	require.NoError(t, err)
	t.Cleanup(func() {
		ctx, cancel := cleanupContext(t)
		defer cancel()

		err := transaction.Rollback(ctx)
		if !errors.Is(err, pgx.ErrTxClosed) {
			assert.NoError(t, err)
		}
	})

	_, err = transaction.Exec(t.Context(), "LOCK TABLE public.cms_users IN ACCESS EXCLUSIVE MODE")
	require.NoError(t, err)
}

func blockedAPIUserLookup(t *testing.T, observer *pgx.Conn, role string) bool {
	t.Helper()

	var blocked bool

	err := observer.QueryRow(t.Context(),
		"SELECT EXISTS (SELECT 1 FROM pg_stat_activity WHERE usename = $1 "+
			"AND state = 'active' AND wait_event_type = 'Lock' AND query LIKE '%cms_users%')", role).Scan(&blocked)
	require.NoError(t, err)

	return blocked
}
