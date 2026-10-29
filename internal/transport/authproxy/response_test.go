package authproxy_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGatewayPreservesPublicFlowFailures(t *testing.T) {
	t.Parallel()

	for _, expected := range []int{400, 401, 403, 410, 422} {
		t.Run(http.StatusText(expected), func(t *testing.T) {
			t.Parallel()

			provider := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
				writer.Header().Set("Content-Type", "application/json; charset=utf-8")
				writer.WriteHeader(expected)
				_, err := writer.Write([]byte(`{"error":{"id":"flow_error"}}`))
				assert.NoError(t, err)
			}))
			t.Cleanup(provider.Close)

			server := gatewayServer(t, provider.URL)
			status, _, body := gatewayResponse(t, server, http.MethodGet, "/auth/sessions/whoami", "", "")
			assert.Equal(t, expected, status)
			assert.JSONEq(t, `{"error":{"id":"flow_error"}}`, body)
		})
	}
}

func TestGatewayRejectsTruncatedRedirectAtomically(t *testing.T) {
	t.Parallel()

	provider := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		writer.Header().Set("Content-Length", "900")
		writer.Header().Set("Location", gatewayOrigin+"/admin/login")
		writer.Header().Set("Set-Cookie", "ory_kratos_session=opaque; Path=/; HttpOnly; Secure; SameSite=Lax")
		writer.WriteHeader(http.StatusSeeOther)
		_, err := writer.Write([]byte("{}"))
		assert.NoError(t, err)
	}))
	t.Cleanup(provider.Close)

	server := gatewayServer(t, provider.URL)
	status, headers, _ := gatewayResponse(t, server, http.MethodGet, "/auth/sessions/whoami", "", "")
	assert.Equal(t, http.StatusBadGateway, status)
	assert.Empty(t, headers.Get("Location"))
	assert.Empty(t, headers.Values("Set-Cookie"))
}

func TestGatewayRejectsOversizedResponseHeaders(t *testing.T) {
	t.Parallel()

	provider := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		writer.Header().Set("Content-Type", "application/json")
		writer.Header().Set("X-Oversized", strings.Repeat("x", 65537))

		_, err := writer.Write([]byte("{}"))
		if err != nil {
			return
		}
	}))
	t.Cleanup(provider.Close)

	server := gatewayServer(t, provider.URL)
	status, headers, _ := gatewayResponse(t, server, http.MethodGet, "/auth/sessions/whoami", "", "")
	assert.Equal(t, http.StatusBadGateway, status)
	assert.Empty(t, headers.Get("X-Oversized"))
}
