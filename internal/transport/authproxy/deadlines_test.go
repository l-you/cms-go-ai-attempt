package authproxy_test

import (
	"crypto/rand"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/transport/authproxy"
)

const fixtureProviderOrigin = "http://ory.test"

func TestGatewayConfigurationBounds(t *testing.T) {
	t.Parallel()

	password := rand.Text()
	credentials := "http://" + url.UserPassword("fixture", password).String() + "@ory.test"

	tests := []authproxy.Options{
		{UpstreamOrigin: "", PublicOrigin: gatewayOrigin, Timeout: time.Second},
		{UpstreamOrigin: credentials, PublicOrigin: gatewayOrigin, Timeout: time.Second},
		{UpstreamOrigin: "http://ory.test/admin", PublicOrigin: gatewayOrigin, Timeout: time.Second},
		{UpstreamOrigin: fixtureProviderOrigin, PublicOrigin: "http://cms.test", Timeout: time.Second},
		{UpstreamOrigin: fixtureProviderOrigin, PublicOrigin: "https://cms.test/path", Timeout: time.Second},
		{UpstreamOrigin: fixtureProviderOrigin, PublicOrigin: gatewayOrigin, Timeout: 0},
		{UpstreamOrigin: fixtureProviderOrigin, PublicOrigin: gatewayOrigin, Timeout: 6 * time.Second},
	}

	for _, options := range tests {
		_, err := authproxy.NewHandler(options)
		require.Error(t, err)
		assert.NotContains(t, err.Error(), password)
	}
}

func TestGatewayBoundsSlowIncomingBody(t *testing.T) {
	t.Parallel()

	var requests atomic.Int32

	provider := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {
		requests.Add(1)
	}))
	t.Cleanup(provider.Close)

	endpoint, err := authproxy.NewHandler(authproxy.Options{
		UpstreamOrigin: provider.URL, PublicOrigin: gatewayOrigin, Timeout: 100 * time.Millisecond,
	})
	require.NoError(t, err)
	t.Cleanup(endpoint.CloseIdleConnections)

	server := httptest.NewServer(endpoint)
	t.Cleanup(server.Close)

	var dialer net.Dialer

	connection, err := dialer.DialContext(t.Context(), "tcp", strings.TrimPrefix(server.URL, "http://"))
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, connection.Close()) })
	require.NoError(t, connection.SetReadDeadline(time.Now().Add(2*time.Second)))

	started := time.Now()
	_, err = io.WriteString(connection, "POST /auth/self-service/login HTTP/1.1\r\nHost: cms.example.test\r\n"+
		"Origin: "+gatewayOrigin+"\r\nContent-Type: application/json\r\nContent-Length: 16\r\n\r\n{")
	require.NoError(t, err)
	_, err = io.ReadAll(connection)
	require.NoError(t, err)
	assert.Less(t, time.Since(started), time.Second, "blocked body must end through the actual read deadline")
	assert.Zero(t, requests.Load())
}

func TestGatewayDoesNotReplayStatefulGET(t *testing.T) {
	t.Parallel()

	var requests atomic.Int32

	provider := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		assert.Equal(t, 1, request.ProtoMajor)
		assert.True(t, request.Close, "stateful GETs must not use a reused upstream connection")

		if requests.Add(1) == 1 {
			writer.Header().Set("Content-Type", "application/json")
			_, err := writer.Write([]byte("{}"))
			assert.NoError(t, err)

			return
		}

		connection, _, err := http.NewResponseController(writer).Hijack()
		if !assert.NoError(t, err) {
			return
		}

		assert.NoError(t, connection.Close())
	}))
	t.Cleanup(provider.Close)

	server := gatewayServer(t, provider.URL)
	status, _, _ := gatewayResponse(t, server, http.MethodGet, "/auth/self-service/login/browser", "", "")
	assert.Equal(t, http.StatusOK, status)
	status, _, _ = gatewayResponse(t, server, http.MethodGet, "/auth/self-service/login/browser", "", "")
	assert.Equal(t, http.StatusBadGateway, status)
	assert.EqualValues(t, 2, requests.Load())
}
