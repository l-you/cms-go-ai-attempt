package authproxy_test

import (
	"bufio"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGatewayRatesActualPeerAndKeepsReadBudgetIndependent(t *testing.T) {
	t.Parallel()

	var calls atomic.Int32

	provider := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		writer.Header().Set("Content-Type", "application/json")
		_, err := writer.Write([]byte("{}"))
		assert.NoError(t, err)
	}))
	t.Cleanup(provider.Close)

	server := gatewayServer(t, provider.URL)

	for range 10 {
		status, _, _ := gatewayResponse(t, server, http.MethodGet, "/auth/self-service/login/browser", "", "")
		assert.Equal(t, http.StatusOK, status)
	}

	for _, forged := range []string{"198.51.100.1", "203.0.113.1"} {
		request, err := http.NewRequestWithContext(t.Context(), http.MethodGet,
			server.URL+"/auth/self-service/login/browser", nil)
		require.NoError(t, err)
		request.Header.Set("X-Forwarded-For", forged)

		response, err := server.Client().Do(request)
		require.NoError(t, err)
		require.NoError(t, response.Body.Close())
		assert.Equal(t, http.StatusTooManyRequests, response.StatusCode)
	}

	status, _, _ := gatewayResponse(t, server, http.MethodGet, "/auth/sessions/whoami", "", "")
	assert.Equal(t, http.StatusOK, status)
	assert.EqualValues(t, 11, calls.Load())
}

func TestGatewayRateRejectionDoesNotDrainSlowBody(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		header  string
		partial string
	}{
		{name: "fixed length", header: "Content-Length: 16", partial: "{"},
		{name: "chunked", header: "Transfer-Encoding: chunked", partial: "10\r\n{"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			var calls atomic.Int32

			provider := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
				calls.Add(1)
				writer.Header().Set("Content-Type", "application/json")
				_, err := writer.Write([]byte("{}"))
				assert.NoError(t, err)
			}))
			t.Cleanup(provider.Close)

			server := gatewayServer(t, provider.URL)

			for range 5 {
				status, _, _ := gatewayResponse(t, server, http.MethodPost, gatewayLoginPath, gatewayOrigin, "{}")
				require.Equal(t, http.StatusOK, status)
			}

			var dialer net.Dialer

			connection, err := dialer.DialContext(t.Context(), "tcp", strings.TrimPrefix(server.URL, "http://"))
			require.NoError(t, err)
			t.Cleanup(func() { assert.NoError(t, connection.Close()) })
			require.NoError(t, connection.SetReadDeadline(time.Now().Add(500*time.Millisecond)))

			_, err = io.WriteString(connection, "POST /auth/self-service/login HTTP/1.1\r\nHost: cms.example.test\r\n"+
				"Origin: "+gatewayOrigin+"\r\nContent-Type: application/json\r\n"+test.header+"\r\n\r\n"+test.partial)
			require.NoError(t, err)
			response, err := http.ReadResponse(bufio.NewReader(connection), nil)
			require.NoError(t, err)
			require.NoError(t, response.Body.Close())
			assert.Equal(t, http.StatusTooManyRequests, response.StatusCode)
			assert.True(t, response.Close)
			assert.EqualValues(t, 5, calls.Load())
		})
	}
}
