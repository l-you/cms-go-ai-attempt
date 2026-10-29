package authproxy_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/transport/authproxy"
)

const gatewayOrigin = "https://cms.example.test"

func gatewayServer(t *testing.T, provider string) *httptest.Server {
	t.Helper()

	endpoint, err := authproxy.NewHandler(authproxy.Options{
		UpstreamOrigin: provider, PublicOrigin: gatewayOrigin, Timeout: time.Second,
	})
	require.NoError(t, err)
	t.Cleanup(endpoint.CloseIdleConnections)

	server := httptest.NewServer(endpoint)
	t.Cleanup(server.Close)

	return server
}

func gatewayResponse(t *testing.T, server *httptest.Server, method, path, origin, body string) (
	int, http.Header, string,
) {
	t.Helper()

	request, err := http.NewRequestWithContext(t.Context(), method, server.URL+path, strings.NewReader(body))
	require.NoError(t, err)
	request.Header.Set("Accept", "application/json")
	request.Header.Set("Content-Type", "application/json")
	request.Host = "attacker.test"
	request.Header.Set("Forwarded", "host=attacker.test")
	request.Header.Set("X-Forwarded-For", "198.51.100.1")
	request.Header.Set("Origin", origin)

	client := *server.Client()
	client.CheckRedirect = func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse }
	response, err := client.Do(request)
	require.NoError(t, err)

	encoded, readErr := io.ReadAll(response.Body)
	closeErr := response.Body.Close()

	require.NoError(t, readErr)
	require.NoError(t, closeErr)

	return response.StatusCode, response.Header, string(encoded)
}

func TestGatewayPinsUpstreamRequestAndHeaders(t *testing.T) {
	t.Parallel()

	provider := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		assert.Equal(t, "/sessions/whoami?check=1", request.URL.RequestURI())
		assert.Equal(t, "cms.example.test", request.Host)
		assert.Empty(t, request.Header.Get("Forwarded"))
		assert.Empty(t, request.Header.Get("X-Forwarded-For"))
		writer.Header().Set("Content-Type", "application/json")
		writer.Header().Set("X-Provider-Internal", "private")
		_, err := writer.Write([]byte("{}"))
		assert.NoError(t, err)
	}))
	t.Cleanup(provider.Close)

	server := gatewayServer(t, provider.URL)
	status, headers, body := gatewayResponse(t, server, http.MethodGet,
		"/auth/sessions/whoami?check=1", "", "")
	assert.Equal(t, http.StatusOK, status)
	assert.JSONEq(t, "{}", body)
	assert.Equal(t, "no-store", headers.Get("Cache-Control"))
	assert.Empty(t, headers.Get("X-Provider-Internal"))
}

func TestGatewayRejectsUnsafeResponses(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		status   int
		location string
		body     string
	}{
		{name: "oversized", status: 200, location: "", body: `{"padding":"` + strings.Repeat("x", 65537) + `"}`},
		{name: "malformed", status: 200, location: "", body: "{provider-private"},
		{name: "failure", status: 500, location: "", body: `{"private":"provider-private"}`},
		{name: "private redirect", status: 307, location: "http://127.0.0.1:4434/admin/identities", body: ""},
		{name: "foreign redirect", status: 303, location: "https://attacker.test/admin/", body: ""},
		{name: "prefix redirect", status: 303, location: gatewayOrigin + "/administrator", body: ""},
		{name: "dot redirect", status: 303, location: gatewayOrigin + "/admin/../outside", body: ""},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			provider := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
				writer.Header().Set("Content-Type", "application/json")
				writer.Header().Set("Location", test.location)
				writer.Header().Set("Set-Cookie", "ory_kratos_session=private; Secure; HttpOnly; Path=/; SameSite=Lax")
				writer.WriteHeader(test.status)
				_, err := writer.Write([]byte(test.body))
				assert.NoError(t, err)
			}))
			t.Cleanup(provider.Close)

			server := gatewayServer(t, provider.URL)
			status, headers, body := gatewayResponse(t, server, http.MethodGet, "/auth/sessions/whoami", "", "")
			assert.Equal(t, http.StatusBadGateway, status)
			assert.Empty(t, headers.Values("Set-Cookie"))
			assert.Empty(t, headers.Get("Location"))
			assert.NotContains(t, body, "private")
			assert.NotContains(t, body, "attacker")
		})
	}
}
