package authproxy_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGatewayCredentialIsolation(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name                  string
		cookie                string
		authorization         string
		expectedCookie        string
		expectedAuthorization string
		status                int
	}{
		{name: "unrelated cookie", cookie: "unrelated=private", authorization: "",
			expectedCookie: "", expectedAuthorization: "", status: 200},
		{name: "session cookie", cookie: "unrelated=private; ory_kratos_session=opaque", authorization: "",
			expectedCookie: "ory_kratos_session=opaque", expectedAuthorization: "", status: 200},
		{name: "bearer", cookie: "", authorization: "bearer opaque",
			expectedCookie: "", expectedAuthorization: "Bearer opaque", status: 200},
		{name: "ambiguous", cookie: "ory_kratos_session=opaque", authorization: "Bearer opaque",
			expectedCookie: "", expectedAuthorization: "", status: 400},
		{name: "duplicates", cookie: "ory_kratos_session=first; ory_kratos_session=second", authorization: "",
			expectedCookie: "", expectedAuthorization: "", status: 400},
		{name: "bad bearer", cookie: "", authorization: "Bearer two tokens",
			expectedCookie: "", expectedAuthorization: "", status: 400},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			var calls atomic.Int32

			provider := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
				calls.Add(1)
				assert.Equal(t, test.expectedCookie, request.Header.Get("Cookie"))
				assert.Equal(t, test.expectedAuthorization, request.Header.Get("Authorization"))
				writer.Header().Set("Content-Type", "application/json")
				_, err := writer.Write([]byte("{}"))
				assert.NoError(t, err)
			}))
			t.Cleanup(provider.Close)

			server := gatewayServer(t, provider.URL)
			request, err := http.NewRequestWithContext(t.Context(), http.MethodGet, server.URL+"/auth/sessions/whoami", nil)
			require.NoError(t, err)
			request.Header.Set("Cookie", test.cookie)
			request.Header.Set("Authorization", test.authorization)

			if test.authorization == "" {
				request.Header.Del("Authorization")
			}

			response, err := server.Client().Do(request)
			require.NoError(t, err)

			_, readErr := io.ReadAll(response.Body)
			closeErr := response.Body.Close()

			require.NoError(t, readErr)
			require.NoError(t, closeErr)
			assert.Equal(t, test.status, response.StatusCode)

			if test.status == http.StatusOK {
				assert.EqualValues(t, 1, calls.Load())
			} else {
				assert.Zero(t, calls.Load())
			}
		})
	}
}

func TestGatewayResponseCookiesAndSafeRedirect(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		cookie         string
		location       string
		providerStatus int
		expectedStatus int
	}{
		{name: "signed session", cookie: "ory_kratos_session=opaque; Path=/; Secure; HttpOnly; SameSite=Lax",
			location: "", providerStatus: 200, expectedStatus: 200},
		{name: "deletion", cookie: "ory_kratos_session=; Max-Age=0; Path=/; Secure; HttpOnly; SameSite=Lax",
			location: "", providerStatus: 204, expectedStatus: 204},
		{name: "safe redirect", cookie: "ory_kratos_session=opaque; Path=/; Secure; HttpOnly; SameSite=Lax",
			location: gatewayOrigin + "/admin/login?flow=id", providerStatus: 303, expectedStatus: 303},
		{name: "unrelated", cookie: "unrelated=private; Path=/; Secure; HttpOnly; SameSite=Lax",
			location: "", providerStatus: 200, expectedStatus: 502},
		{name: "insecure", cookie: "ory_kratos_session=opaque; Path=/; HttpOnly; SameSite=Lax",
			location: "", providerStatus: 200, expectedStatus: 502},
		{name: "wrong domain", cookie: "ory_kratos_session=opaque; Domain=other.test; Path=/; Secure; HttpOnly; SameSite=Lax",
			location: "", providerStatus: 200, expectedStatus: 502},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			provider := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
				writer.Header().Set("Content-Type", "application/json")
				writer.Header().Set("Location", test.location)
				writer.Header().Set("Set-Cookie", test.cookie)
				writer.WriteHeader(test.providerStatus)

				if test.providerStatus != http.StatusNoContent {
					_, err := writer.Write([]byte("{}"))
					assert.NoError(t, err)
				}
			}))
			t.Cleanup(provider.Close)

			server := gatewayServer(t, provider.URL)
			status, headers, _ := gatewayResponse(t, server, http.MethodGet, "/auth/sessions/whoami", "", "")
			assert.Equal(t, test.expectedStatus, status)

			if test.expectedStatus == http.StatusBadGateway {
				assert.Empty(t, headers.Values("Set-Cookie"))
				assert.Empty(t, headers.Get("Location"))
			} else {
				expected, err := http.ParseSetCookie(test.cookie)
				require.NoError(t, err)
				assert.Equal(t, expected.String(), headers.Get("Set-Cookie"))
				assert.Equal(t, test.location, headers.Get("Location"))
			}
		})
	}
}
