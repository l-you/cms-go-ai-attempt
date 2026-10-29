package application_test

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identity"
)

type absentCredentialAuthenticator struct {
	calls atomic.Int32
}

func (authenticator *absentCredentialAuthenticator) Authenticate(
	_ context.Context, _ application.Credential,
) (application.Principal, error) {
	authenticator.calls.Add(1)

	return application.Principal{}, application.ErrAuthenticationUnavailable
}

func TestAuthScopeAbsentCredentialNeverInvokesAuthenticator(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()

	var (
		authenticator absentCredentialAuthenticator
		credential    application.Credential
	)

	scope, err := application.NewAuthScope(ctx, &authenticator, credential,
		application.AuditContext{RequestID: trustedAuthRequestID})
	require.NoError(t, err)
	_, err = scope.Require(ctx, identity.ReadSelf)
	require.ErrorIs(t, err, application.ErrUnauthenticated)
	_, err = scope.Require(ctx, identity.Capability(0))
	require.ErrorIs(t, err, application.ErrForbidden)
	assert.Zero(t, authenticator.calls.Load())

	cancel()

	_, err = scope.Require(context.Background(), identity.ReadSelf)
	require.ErrorIs(t, err, context.Canceled)
	assert.Zero(t, authenticator.calls.Load())
}
