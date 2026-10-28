package application_test

import (
	"context"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/identity"
)

type authFixture struct {
	verified     application.VerifiedIdentity
	user         identity.User
	found        bool
	sessionError error
	storeError   error
	sessionCalls atomic.Int32
	storeCalls   atomic.Int32
	verifyHook   func(context.Context) error
}

func newAuthFixture(t *testing.T, role identity.Role, active bool) *authFixture {
	t.Helper()

	externalID, err := identifier.Parse("880052ae-d32c-4b56-b82d-0dc711080910")
	require.NoError(t, err)
	userID, err := identifier.Parse("017f22e2-79b0-7cc3-98c4-dc0c0c07398f")
	require.NoError(t, err)
	email, err := identity.ParseEmail("editor@example.test")
	require.NoError(t, err)
	user, err := identity.NewUser(userID, externalID, email, role, active)
	require.NoError(t, err)

	var fixture authFixture

	fixture.verified = application.VerifiedIdentity{ID: externalID, Email: email}
	fixture.user, fixture.found = user, true

	return &fixture
}

func (fixture *authFixture) Verify(ctx context.Context, _ application.Credential) (
	application.VerifiedIdentity, error,
) {
	fixture.sessionCalls.Add(1)

	if fixture.verifyHook != nil {
		err := fixture.verifyHook(ctx)
		if err != nil {
			return application.VerifiedIdentity{}, err
		}
	}

	return fixture.verified, fixture.sessionError
}

func (fixture *authFixture) Find(_ context.Context, _ identifier.ID) (identity.User, bool, error) {
	fixture.storeCalls.Add(1)

	return fixture.user, fixture.found, fixture.storeError
}

func fixtureCredential(t *testing.T) application.Credential {
	t.Helper()

	credential, err := application.NewBearerCredential("opaque-fixture-value")
	require.NoError(t, err)

	return credential
}

func fixtureAuth(t *testing.T, fixture *authFixture) *application.Auth {
	t.Helper()

	service, err := application.NewAuth(fixture, fixture)
	require.NoError(t, err)

	return service
}
