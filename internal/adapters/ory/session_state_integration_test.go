//go:build integration

package ory_test

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/ory/session"
	"github.com/RevoTale/cms-go/internal/application"
)

func TestSessionVerifierDisabledIdentity(t *testing.T) {
	t.Parallel()

	fixture := startOryFixture(t)
	account := fixture.createPasswordIdentity(t)
	authenticated := fixture.loginNative(t, account)
	verifier, err := session.NewVerifier(fixture.publicURL, time.Second)
	require.NoError(t, err)
	t.Cleanup(verifier.CloseIdleConnections)

	credential, err := application.NewBearerCredential(authenticated.token)
	require.NoError(t, err)
	_, err = verifier.Verify(t.Context(), credential)
	require.NoError(t, err)

	ctx, cancel := context.WithTimeout(t.Context(), fixtureHTTPTimeout)
	defer cancel()

	body := strings.NewReader(`[{"op":"replace","path":"/state","value":"inactive"}]`)
	request, err := http.NewRequestWithContext(ctx, http.MethodPatch,
		fixture.adminURL+"/admin/identities/"+account.id, body)
	require.NoError(t, err)
	request.Header.Set("Content-Type", "application/json-patch+json")

	response, err := sendFixtureRequest(request)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, response.status)

	_, err = verifier.Verify(t.Context(), credential)
	require.ErrorIs(t, err, application.ErrUnauthenticated)
	fixture.assertSessionLogsRedacted(t, account, authenticated)
}

func TestSessionVerifierExpiredSession(t *testing.T) {
	t.Parallel()

	fixture := startOryFixture(t)
	account := fixture.createPasswordIdentity(t)
	authenticated := fixture.loginNative(t, account)
	verifier, err := session.NewVerifier(fixture.publicURL, time.Second)
	require.NoError(t, err)
	t.Cleanup(verifier.CloseIdleConnections)

	credential, err := application.NewBearerCredential(authenticated.token)
	require.NoError(t, err)
	_, err = verifier.Verify(t.Context(), credential)
	require.NoError(t, err)

	connection, err := pgx.Connect(t.Context(), fixture.database.oryURL)
	require.NoError(t, err)
	t.Cleanup(func() {
		ctx, cancel := cleanupContext(t)
		defer cancel()

		assert.NoError(t, connection.Close(ctx))
	})

	// Only the owned isolated provider fixture database is changed; whoami must enforce its expiry.
	result, err := connection.Exec(t.Context(),
		"UPDATE sessions SET expires_at = clock_timestamp() - interval '1 second' WHERE id = $1", authenticated.id)
	require.NoError(t, err)
	require.EqualValues(t, 1, result.RowsAffected())

	_, err = verifier.Verify(t.Context(), credential)
	require.ErrorIs(t, err, application.ErrUnauthenticated)
	fixture.assertSessionLogsRedacted(t, account, authenticated)
}
