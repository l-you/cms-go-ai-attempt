//go:build integration

package ory_test

import (
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/ory/session"
	"github.com/RevoTale/cms-go/internal/adapters/postgres"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identity"
)

func TestSessionLocalMapping(t *testing.T) {
	t.Parallel()

	fixture := startOryFixture(t)
	account := fixture.createPasswordIdentity(t)
	authenticated := fixture.loginNative(t, account)
	fixture.lockLocalMappings(t)
	verifier, err := session.NewVerifier(fixture.publicURL, time.Second)
	require.NoError(t, err)
	t.Cleanup(verifier.CloseIdleConnections)

	connection, err := pgx.Connect(t.Context(), fixture.database.apiURL)
	require.NoError(t, err)
	t.Cleanup(func() {
		ctx, cancel := cleanupContext(t)
		defer cancel()

		assert.NoError(t, connection.Close(ctx))
	})

	service, err := application.NewAuth(verifier, postgres.NewUserReader(connection))
	require.NoError(t, err)
	credential, err := application.NewBearerCredential(authenticated.token)
	require.NoError(t, err)
	_, err = service.Authenticate(t.Context(), credential)
	require.ErrorIs(t, err, application.ErrUnauthenticated)

	userID := fixture.createLocalMapping(t, account)
	principal, err := service.Authenticate(t.Context(), credential)
	require.NoError(t, err)
	assert.Equal(t, userID, principal.ID().String())
	assert.Equal(t, identity.Editor, principal.Role())

	_, err = fixture.database.admin.Exec(t.Context(),
		"UPDATE cms_users SET user_role = 1, email = $2 WHERE id = $1", userID, "local-"+account.email)
	require.NoError(t, err)
	principal, err = service.Authenticate(t.Context(), credential)
	require.NoError(t, err)
	assert.Equal(t, identity.Owner, principal.Role())

	_, err = fixture.database.admin.Exec(t.Context(),
		"UPDATE cms_users SET active = false WHERE id = $1", userID)
	require.NoError(t, err)
	_, err = verifier.Verify(t.Context(), credential)
	require.NoError(t, err, "local disablement must not depend on provider revocation")
	_, err = service.Authenticate(t.Context(), credential)
	require.ErrorIs(t, err, application.ErrUnauthenticated)

	fixture.assertSessionLogsRedacted(t, account, authenticated)
}
