package authentication_test

import (
	"context"
	"crypto/rand"
	"net/netip"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identity"
	"github.com/RevoTale/cms-go/internal/transport/authentication"
)

func TestScopeSharesAuthenticationAndQuotaButChecksEveryCapability(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()

	fixture := newSessionFixture(t, identity.Editor)

	var (
		quotas       atomic.Int32
		trustedInput atomic.Bool
	)

	budget := func(peer netip.Addr, now time.Time) bool {
		trustedInput.Store(peer == netip.MustParseAddr("127.0.0.1") && !now.IsZero())
		quotas.Add(1)

		return true
	}
	scope := fixtureScope(ctx, t, fixture, budget)
	_, err := scope.Require(ctx, identity.ReadPublished)
	require.NoError(t, err)
	assert.Zero(t, quotas.Load())
	assert.Zero(t, fixture.calls.Load())

	const concurrent = 20

	completed := make(chan error, concurrent)

	for range concurrent {
		go func() {
			_, err := scope.Require(ctx, identity.ReadSelf)
			completed <- err
		}()
	}

	for range concurrent {
		require.NoError(t, <-completed)
	}

	assert.EqualValues(t, 1, quotas.Load())
	assert.EqualValues(t, 1, fixture.calls.Load())
	assert.EqualValues(t, 1, fixture.lookups.Load())
	assert.True(t, fixture.bounded.Load())
	assert.True(t, trustedInput.Load())

	_, err = scope.Require(ctx, identity.ManageUsers)
	require.ErrorIs(t, err, application.ErrForbidden)
	assert.EqualValues(t, 1, quotas.Load())
	assert.EqualValues(t, 1, fixture.calls.Load())
}

func TestScopeQuotaRejectionAndCancellationPrecedeAuthentication(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()

	fixture := newSessionFixture(t, identity.Owner)

	var quotas atomic.Int32

	scope := fixtureScope(ctx, t, fixture, func(_ netip.Addr, _ time.Time) bool {
		quotas.Add(1)

		return false
	})
	_, err := scope.Require(ctx, identity.ReadSelf)
	require.ErrorIs(t, err, authentication.ErrSessionQuota)
	assert.EqualValues(t, 1, quotas.Load())
	assert.Zero(t, fixture.calls.Load())
	assert.Zero(t, fixture.lookups.Load())

	cancel()

	_, err = scope.Require(context.Background(), identity.ReadSelf)
	require.ErrorIs(t, err, context.Canceled)
	assert.EqualValues(t, 1, quotas.Load())
}

func fixtureScope(ctx context.Context, t *testing.T, fixture *sessionFixture,
	budget authentication.SessionBudget,
) *authentication.Scope {
	t.Helper()

	service, err := application.NewAuth(fixture, fixture)
	require.NoError(t, err)
	credential, err := application.NewBearerCredential(rand.Text())
	require.NoError(t, err)
	scope, err := authentication.NewScope(ctx, service, authentication.Input{
		Credential: credential, Peer: netip.MustParseAddr("127.0.0.1"),
		Audit: application.AuditContext{RequestID: "trusted-scope-request"},
	}, budget)
	require.NoError(t, err)

	return scope
}

func TestUnknownCapabilityNeverConsumesAuthenticationQuota(t *testing.T) {
	t.Parallel()

	for _, permitted := range []bool{true, false} {
		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		t.Cleanup(cancel)

		fixture := newSessionFixture(t, identity.Editor)

		var quotas atomic.Int32

		scope := fixtureScope(ctx, t, fixture, func(_ netip.Addr, _ time.Time) bool {
			quotas.Add(1)

			return permitted
		})
		_, err := scope.Require(ctx, identity.Capability(0))
		require.ErrorIs(t, err, application.ErrForbidden)
		assert.Zero(t, quotas.Load())
		assert.Zero(t, fixture.calls.Load())
	}
}
