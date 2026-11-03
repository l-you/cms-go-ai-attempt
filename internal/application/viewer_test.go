package application_test

import (
	"context"
	"io"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identity"
)

func TestCurrentViewerReturnsOnlyAuthenticatedCMSPrincipal(t *testing.T) {
	t.Parallel()

	for _, role := range []identity.Role{identity.Owner, identity.Editor} {
		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		t.Cleanup(cancel)

		fixture := newAuthFixture(t, role, true)
		scope := fixtureScope(ctx, t, fixture)
		actual, found, err := application.CurrentViewer(ctx, scope)
		require.NoError(t, err)
		require.True(t, found)
		assert.Equal(t, fixture.user.ID(), actual.ID())
		assert.Equal(t, role, actual.Role())
		assert.Equal(t, trustedAuthRequestID, actual.RequestID())

		_, _, err = application.CurrentViewer(ctx, scope)
		require.NoError(t, err)
		assert.EqualValues(t, 1, fixture.sessionCalls.Load())
		assert.EqualValues(t, 1, fixture.storeCalls.Load())
	}
}

func TestCurrentViewerAnonymousStateIsAbsentData(t *testing.T) {
	t.Parallel()

	for _, scenario := range []string{"revoked", "unmapped", inactiveProvisionActor} {
		t.Run(scenario, func(t *testing.T) {
			t.Parallel()

			ctx, cancel := context.WithTimeout(t.Context(), time.Second)
			defer cancel()

			fixture := newAuthFixture(t, identity.Editor, scenario != inactiveProvisionActor)

			if scenario == "revoked" {
				fixture.sessionError = application.ErrUnauthenticated
			}

			if scenario == "unmapped" {
				fixture.found = false
			}

			actual, found, err := application.CurrentViewer(ctx, fixtureScope(ctx, t, fixture))
			require.NoError(t, err)
			assert.False(t, found)
			assert.False(t, actual.ID().Valid())
		})
	}
}

func TestCurrentViewerPreservesInfrastructureFailureAndCancellation(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()

	fixture := newAuthFixture(t, identity.Editor, true)
	fixture.sessionError = io.ErrUnexpectedEOF
	actual, found, err := application.CurrentViewer(ctx, fixtureScope(ctx, t, fixture))
	require.ErrorIs(t, err, application.ErrAuthenticationUnavailable)
	assert.False(t, found)
	assert.False(t, actual.ID().Valid())

	canceled, stop := context.WithCancel(ctx)
	scope := fixtureScope(canceled, t, newAuthFixture(t, identity.Owner, true))

	stop()

	actual, found, err = application.CurrentViewer(canceled, scope)
	require.ErrorIs(t, err, context.Canceled)
	assert.False(t, found)
	assert.False(t, actual.ID().Valid())

	actual, found, err = application.CurrentViewer(ctx, nil)
	require.Error(t, err)
	assert.False(t, found)
	assert.False(t, actual.ID().Valid())
}

func TestCurrentViewerMissingCredentialDoesNotContactPorts(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()

	fixture := newAuthFixture(t, identity.Editor, true)

	var credential application.Credential

	scope, err := application.NewAuthScope(ctx, fixtureAuth(t, fixture), credential,
		application.AuditContext{RequestID: trustedAuthRequestID})
	require.NoError(t, err)

	actual, found, err := application.CurrentViewer(ctx, scope)
	require.NoError(t, err)
	assert.False(t, found)
	assert.False(t, actual.ID().Valid())
	assert.Zero(t, fixture.sessionCalls.Load())
	assert.Zero(t, fixture.storeCalls.Load())
}
