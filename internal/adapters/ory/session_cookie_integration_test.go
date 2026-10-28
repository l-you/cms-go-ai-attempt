//go:build integration

package ory_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/ory/session"
	"github.com/RevoTale/cms-go/internal/application"
)

func TestSessionVerifierSignedCookie(t *testing.T) {
	t.Parallel()

	fixture := startOryFixture(t)
	account := fixture.createPasswordIdentity(t)
	authenticated := fixture.loginBrowser(t, account)
	verifier, err := session.NewVerifier(fixture.publicURL, time.Second)
	require.NoError(t, err)
	t.Cleanup(verifier.CloseIdleConnections)

	credential, err := application.NewCookieCredential(authenticated.token)
	require.NoError(t, err)
	actual, err := verifier.Verify(t.Context(), credential)
	require.NoError(t, err)
	assert.Equal(t, account.id, actual.ID.String())

	tampered, err := application.NewCookieCredential(authenticated.token + "x")
	require.NoError(t, err)
	_, err = verifier.Verify(t.Context(), tampered)
	require.ErrorIs(t, err, application.ErrUnauthenticated)

	fixture.revokeSession(t, authenticated)

	_, err = verifier.Verify(t.Context(), credential)
	require.ErrorIs(t, err, application.ErrUnauthenticated)
	fixture.assertSessionLogsRedacted(t, account, authenticated)
}
