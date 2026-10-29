package authentication_test

import (
	"context"
	"fmt"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/identity"
)

type sessionFixture struct {
	verified application.VerifiedIdentity
	user     identity.User
	calls    atomic.Int32
	lookups  atomic.Int32
	bounded  atomic.Bool
	wait     bool
}

func newSessionFixture(t *testing.T, role identity.Role) *sessionFixture {
	t.Helper()

	externalID, err := identifier.Parse("880052ae-d32c-4b56-b82d-0dc711080910")
	require.NoError(t, err)
	localID, err := identifier.Parse("017f22e2-79b0-7cc3-98c4-dc0c0c07398f")
	require.NoError(t, err)
	email, err := identity.ParseEmail("editor@example.test")
	require.NoError(t, err)
	user, err := identity.NewUser(localID, externalID, email, role, true)
	require.NoError(t, err)

	var fixture sessionFixture

	fixture.verified = application.VerifiedIdentity{ID: externalID, Email: email}
	fixture.user = user

	return &fixture
}

func (fixture *sessionFixture) Verify(ctx context.Context, _ application.Credential) (
	application.VerifiedIdentity, error,
) {
	fixture.calls.Add(1)

	_, bounded := ctx.Deadline()
	fixture.bounded.Store(bounded)

	if fixture.wait {
		<-ctx.Done()

		return application.VerifiedIdentity{}, fmt.Errorf("fixture canceled: %w", ctx.Err())
	}

	return fixture.verified, nil
}

func (fixture *sessionFixture) Find(_ context.Context, _ identifier.ID) (identity.User, bool, error) {
	fixture.lookups.Add(1)

	return fixture.user, true, nil
}
