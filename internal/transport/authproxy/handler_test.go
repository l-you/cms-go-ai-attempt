package authproxy_test

import (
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

const gatewayLoginPath = "/auth/self-service/login"

func TestGatewayDeniesBeforeUpstream(t *testing.T) {
	t.Parallel()

	var requests atomic.Int32

	provider := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {
		requests.Add(1)
	}))
	t.Cleanup(provider.Close)

	gateway, err := authproxy.NewHandler(authproxy.Options{
		UpstreamOrigin: provider.URL, PublicOrigin: "https://cms.example.test", Timeout: time.Second,
	})
	require.NoError(t, err)
	t.Cleanup(gateway.CloseIdleConnections)

	server := httptest.NewServer(gateway)
	t.Cleanup(server.Close)

	request, err := http.NewRequestWithContext(t.Context(), http.MethodPost,
		server.URL+"/auth/admin/identities", strings.NewReader("{}"))
	require.NoError(t, err)
	response, err := server.Client().Do(request)
	require.NoError(t, err)
	require.NoError(t, response.Body.Close())
	assert.Equal(t, http.StatusNotFound, response.StatusCode)
	assert.Zero(t, requests.Load())
}

func TestGatewayQueryCannotChangeNetworkDestination(t *testing.T) {
	t.Parallel()

	var privateRequests atomic.Int32

	private := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {
		privateRequests.Add(1)
	}))
	t.Cleanup(private.Close)

	provider := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		assert.Equal(t, "cms.example.test", request.Host)
		assert.Equal(t, "/sessions/whoami", request.URL.Path)
		assert.Equal(t, private.URL+"/admin/identities", request.URL.Query().Get("next"))
		writer.Header().Set("Content-Type", "application/json")
		_, err := writer.Write([]byte("{}"))
		assert.NoError(t, err)
	}))
	t.Cleanup(provider.Close)

	server := gatewayServer(t, provider.URL)
	status, _, _ := gatewayResponse(t, server, http.MethodGet,
		"/auth/sessions/whoami?next="+url.QueryEscape(private.URL+"/admin/identities"), "", "")
	assert.Equal(t, http.StatusOK, status)
	assert.Zero(t, privateRequests.Load(), "query data must not control transport authority")
}

func TestGatewayRejectsOriginBodyAndEncodedPathsBeforeUpstream(t *testing.T) {
	t.Parallel()

	var requests atomic.Int32

	provider := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {
		requests.Add(1)
	}))
	t.Cleanup(provider.Close)

	server := gatewayServer(t, provider.URL)
	tests := []struct {
		method string
		path   string
		origin string
		body   string
		status int
	}{
		{method: http.MethodGet, path: "/auth/%73essions/whoami", origin: "", body: "", status: 404},
		{method: http.MethodGet, path: "/auth/identities", origin: "", body: "", status: 404},
		{method: http.MethodPost, path: "/auth/sessions/whoami", origin: gatewayOrigin, body: "{}", status: 404},
		{method: http.MethodPost, path: gatewayLoginPath, origin: "", body: "{}", status: 403},
		{method: http.MethodPost, path: gatewayLoginPath, origin: "https://attacker.test", body: "{}", status: 403},
		{method: http.MethodGet, path: "/auth/sessions/whoami", origin: "https://attacker.test", body: "", status: 403},
		{method: http.MethodPost, path: gatewayLoginPath, origin: gatewayOrigin,
			body: strings.Repeat("x", 16385), status: 413},
	}

	for _, test := range tests {
		status, _, _ := gatewayResponse(t, server, test.method, test.path, test.origin, test.body)
		assert.Equal(t, test.status, status)
	}

	assert.Zero(t, requests.Load())
}
