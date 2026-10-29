package authentication_test

import (
	"context"
	"net/netip"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identity"
	"github.com/RevoTale/cms-go/internal/transport/authentication"
)

func TestScopeRequiresBoundedContextAndExplicitComposition(t *testing.T) {
	t.Parallel()

	fixture := newSessionFixture(t, identity.Editor)
	service, err := application.NewAuth(fixture, fixture)
	require.NoError(t, err)

	input := authentication.Input{Credential: application.Credential{},
		Peer: netip.MustParseAddr("192.0.2.1"), Audit: application.AuditContext{RequestID: "trusted-request"}}
	budget := func(_ netip.Addr, _ time.Time) bool { return true }

	_, err = authentication.NewScope(context.Background(), service, input, budget)
	require.Error(t, err)
	_, err = authentication.NewScope(t.Context(), service, input, nil)
	require.Error(t, err)

	input.Peer = netip.Addr{}
	_, err = authentication.NewScope(t.Context(), service, input, budget)
	require.Error(t, err)

	var absent *authentication.Scope

	_, err = absent.Require(t.Context(), identity.ReadSelf)
	require.ErrorIs(t, err, application.ErrAuthenticationUnavailable)
}

func TestScopeCanonicalDeadlineReachesSessionLookup(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		defer cancel()

		fixture := newSessionFixture(t, identity.Editor)
		fixture.wait = true
		scope := fixtureScope(ctx, t, fixture, func(_ netip.Addr, _ time.Time) bool { return true })
		_, err := scope.Require(ctx, identity.ReadSelf)
		require.ErrorIs(t, err, context.DeadlineExceeded)
		assert.EqualValues(t, 1, fixture.calls.Load())
		assert.True(t, fixture.bounded.Load())
		assert.Zero(t, fixture.lookups.Load())

		var unconfigured authentication.Scope

		_, err = unconfigured.Require(t.Context(), identity.ReadSelf)
		require.ErrorIs(t, err, application.ErrAuthenticationUnavailable)
	})
}
