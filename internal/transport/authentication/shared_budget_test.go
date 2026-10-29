package authentication_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/identity"
	"github.com/RevoTale/cms-go/internal/transport/authentication"
	"github.com/RevoTale/cms-go/internal/transport/authproxy"
)

func TestProtectedScopeAndGatewayShareOneSessionBucket(t *testing.T) {
	t.Parallel()

	var upstreamCalls atomic.Int32

	upstream := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		upstreamCalls.Add(1)
		writer.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(upstream.Close)

	gateway, err := authproxy.NewHandler(authproxy.Options{
		UpstreamOrigin: upstream.URL, PublicOrigin: "https://cms.example.test", Timeout: time.Second,
	})
	require.NoError(t, err)
	t.Cleanup(gateway.CloseIdleConnections)

	peer := netip.MustParseAddr("127.0.0.1")
	// A controlled future instant prevents real wall time from refilling the unit-test bucket.
	when := time.Now().Add(time.Minute)

	const burst = 20

	for range burst {
		require.True(t, gateway.AllowSessionLookup(peer, when))
	}

	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()

	fixture := newSessionFixture(t, identity.Editor)
	scope := fixtureScope(ctx, t, fixture, gateway.AllowSessionLookup)
	_, err = scope.Require(ctx, identity.ReadSelf)
	require.ErrorIs(t, err, authentication.ErrSessionQuota)
	assert.Zero(t, fixture.calls.Load())

	server := httptest.NewServer(gateway)
	t.Cleanup(server.Close)

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, server.URL+"/auth/sessions/whoami", nil)
	require.NoError(t, err)
	response, err := server.Client().Do(request)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, response.Body.Close()) })
	assert.Equal(t, http.StatusTooManyRequests, response.StatusCode)
	assert.Zero(t, upstreamCalls.Load())
}
