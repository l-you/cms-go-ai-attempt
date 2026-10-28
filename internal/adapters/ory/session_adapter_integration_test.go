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

func TestSessionVerifierNative(t *testing.T) {
	t.Parallel()

	fixture := startOryFixture(t)
	account := fixture.createPasswordIdentity(t)
	authenticated := fixture.loginNative(t, account)
	verifier, err := session.NewVerifier(fixture.publicURL, time.Second)
	require.NoError(t, err)
	t.Cleanup(verifier.CloseIdleConnections)

	credential, err := application.NewBearerCredential(authenticated.token)
	require.NoError(t, err)
	actual, err := verifier.Verify(t.Context(), credential)
	require.NoError(t, err)
	assert.Equal(t, account.id, actual.ID.String())

	sameEmail := account.email == actual.Email.String()
	assert.True(t, sameEmail, "native verifier must identify the provisioned mailbox")

	invalid, err := application.NewBearerCredential("opaque-invalid-session")
	require.NoError(t, err)
	_, err = verifier.Verify(t.Context(), invalid)
	require.ErrorIs(t, err, application.ErrUnauthenticated)

	fixture.revokeSession(t, authenticated)

	_, err = verifier.Verify(t.Context(), credential)
	require.ErrorIs(t, err, application.ErrUnauthenticated)
	fixture.assertSessionLogsRedacted(t, account, authenticated)
}
