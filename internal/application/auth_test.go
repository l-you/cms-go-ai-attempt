package application_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/identity"
)

var errSensitiveAuthFixture = errors.New("synthetic-sensitive-provider-diagnostic")

func TestAuthMapsOnlyLocalAuthority(t *testing.T) {
	t.Parallel()

	for _, role := range []identity.Role{identity.Owner, identity.Editor} {
		fixture := newAuthFixture(t, role, true)
		service := fixtureAuth(t, fixture)
		principal, err := service.Authenticate(t.Context(), fixtureCredential(t))
		require.NoError(t, err)
		assert.Equal(t, fixture.user.ID(), principal.ID())
		assert.Equal(t, role, principal.Role())
		assert.EqualValues(t, 1, fixture.sessionCalls.Load())
		assert.EqualValues(t, 1, fixture.storeCalls.Load())
	}
}

func TestAuthUsesStableIdentityNotMutableEmail(t *testing.T) {
	t.Parallel()

	fixture := newAuthFixture(t, identity.Editor, true)
	email, err := identity.ParseEmail("updated@example.test")
	require.NoError(t, err)

	fixture.verified.Email = email
	principal, err := fixtureAuth(t, fixture).Authenticate(t.Context(), fixtureCredential(t))
	require.NoError(t, err)
	assert.Equal(t, fixture.user.ID(), principal.ID())
}

func TestAuthRejectsUntrustedIdentityOrMapping(t *testing.T) {
	t.Parallel()

	for _, scenario := range []string{
		"missing mapping", "disabled", "invalid identity", "invalid traits", "wrong mapping",
	} {
		fixture := newAuthFixture(t, identity.Editor, scenario != "disabled")

		switch scenario {
		case "missing mapping":
			fixture.found = false
		case "invalid identity":
			var invalid identifier.ID

			fixture.verified.ID = invalid
		case "invalid traits":
			var invalid identity.Email

			fixture.verified.Email = invalid
		case "wrong mapping":
			other, err := identifier.Parse("880052ae-d32c-4b56-b82d-0dc711080911")
			require.NoError(t, err)

			fixture.verified.ID = other
		}

		principal, err := fixtureAuth(t, fixture).Authenticate(t.Context(), fixtureCredential(t))
		require.ErrorIs(t, err, application.ErrUnauthenticated)
		assert.False(t, principal.ID().Valid())
	}
}

func TestAuthRejectsAbsentOrRevokedSessionBeforeStorage(t *testing.T) {
	t.Parallel()

	fixture := newAuthFixture(t, identity.Editor, true)
	service := fixtureAuth(t, fixture)

	var absent application.Credential

	_, err := service.Authenticate(t.Context(), absent)
	require.ErrorIs(t, err, application.ErrUnauthenticated)
	assert.Zero(t, fixture.sessionCalls.Load())

	fixture.sessionError = application.ErrUnauthenticated
	_, err = service.Authenticate(t.Context(), fixtureCredential(t))
	require.ErrorIs(t, err, application.ErrUnauthenticated)
	assert.Zero(t, fixture.storeCalls.Load())
}

func TestAuthRedactsInfrastructureFailures(t *testing.T) {
	t.Parallel()

	for _, duringSession := range []bool{true, false} {
		fixture := newAuthFixture(t, identity.Editor, true)
		if duringSession {
			fixture.sessionError = errSensitiveAuthFixture
		} else {
			fixture.storeError = errSensitiveAuthFixture
		}

		_, err := fixtureAuth(t, fixture).Authenticate(t.Context(), fixtureCredential(t))
		require.ErrorIs(t, err, application.ErrAuthenticationUnavailable)
		require.ErrorIs(t, err, errSensitiveAuthFixture)
		diagnostic := fmt.Sprintf("%v %+v %#v", err, err, err)
		exposed := strings.Contains(diagnostic, errSensitiveAuthFixture.Error())
		assert.False(t, exposed, "public formatting must not expose provider/storage diagnostic values")
	}
}

func TestAuthCancellationAndConfiguration(t *testing.T) {
	t.Parallel()

	fixture := newAuthFixture(t, identity.Editor, true)
	_, err := application.NewAuth(nil, fixture)
	require.Error(t, err)
	_, err = application.NewAuth(fixture, nil)
	require.Error(t, err)

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	_, err = fixtureAuth(t, fixture).Authenticate(ctx, fixtureCredential(t))
	require.ErrorIs(t, err, context.Canceled)
	assert.Zero(t, fixture.sessionCalls.Load())

	fixture.sessionError = io.ErrUnexpectedEOF
	_, err = fixtureAuth(t, fixture).Authenticate(t.Context(), fixtureCredential(t))
	require.ErrorIs(t, err, io.ErrUnexpectedEOF)
}
