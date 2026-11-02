package transport_test

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/transport"
)

func TestRouterPreservesExactEntrypoints(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		method, path string
		status       int
	}{
		{method: http.MethodPost, path: "/graphql", status: http.StatusAccepted},
		{method: http.MethodGet, path: "/health/live", status: http.StatusNoContent},
		{method: http.MethodGet, path: "/health/ready", status: http.StatusNoContent},
		{method: http.MethodGet, path: "/auth/sessions/whoami", status: http.StatusCreated},
		{method: http.MethodGet, path: "/auth/self-service/login/browser", status: http.StatusCreated},
	} {
		server, calls := routerFixture(t)
		status, _ := routerRequest(t, server, test.method, test.path)
		assert.Equal(t, test.status, status)
		assert.EqualValues(t, 1, calls.Load())
	}
}

func TestRouterRejectsUncleanEncodedAndPrivatePathsWithoutRedirect(t *testing.T) {
	t.Parallel()

	for _, path := range []string{
		"/auth//sessions/whoami", "/auth/./sessions/whoami", "/auth/../auth/sessions/whoami",
		"/other/../auth/sessions/whoami", "/auth/%2e%2e/admin/identities",
		"/%61uth/sessions/whoami", "/auth/%2Fsessions/whoami", "/auth/%25sessions/whoami",
		"/auth/%5csessions/whoami", "/auth/admin/identities", "/auth/identities",
		"/auth/self-service/registration/browser", "/auth", "/auth/", "/graphql/", "/health/live/",
	} {
		t.Run(path, func(t *testing.T) {
			t.Parallel()

			server, calls := routerFixture(t)
			status, headers := routerRequest(t, server, http.MethodGet, path)
			assert.Equal(t, http.StatusNotFound, status)
			assert.Empty(t, headers.Get("Location"))
			assert.Equal(t, "no-store", headers.Get("Cache-Control"))
			assert.Zero(t, calls.Load())
		})
	}
}

func TestRouterRequiresAllEntrypointHandlers(t *testing.T) {
	t.Parallel()

	handler := http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		writer.WriteHeader(http.StatusNoContent)
	})
	_, err := transport.NewRouter(nil, handler, handler)
	require.Error(t, err)
	_, err = transport.NewRouter(handler, nil, handler)
	require.Error(t, err)
	_, err = transport.NewRouter(handler, handler, nil)
	require.Error(t, err)
}

func routerFixture(t *testing.T) (*httptest.Server, *atomic.Int32) {
	t.Helper()

	var calls atomic.Int32

	handler := func(status int) http.HandlerFunc {
		return func(writer http.ResponseWriter, _ *http.Request) {
			calls.Add(1)
			writer.WriteHeader(status)
		}
	}
	router, err := transport.NewRouter(handler(http.StatusAccepted), handler(http.StatusCreated),
		handler(http.StatusNoContent))
	require.NoError(t, err)

	server := httptest.NewServer(router)
	t.Cleanup(server.Close)

	return server, &calls
}

func routerRequest(t *testing.T, server *httptest.Server, method, path string) (int, http.Header) {
	t.Helper()

	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()

	request, err := http.NewRequestWithContext(ctx, method, server.URL+path, nil)
	require.NoError(t, err)

	client := server.Client()
	client.CheckRedirect = func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse }
	response, err := client.Do(request)
	require.NoError(t, err)
	require.NoError(t, response.Body.Close())

	return response.StatusCode, response.Header.Clone()
}

func TestRouterRejectsActualAbsoluteFormRequest(t *testing.T) {
	t.Parallel()

	server, calls := routerFixture(t)

	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()

	var dialer net.Dialer

	connection, err := dialer.DialContext(ctx, "tcp", server.Listener.Addr().String())

	require.NoError(t, err)

	defer func() { require.NoError(t, connection.Close()) }()

	require.NoError(t, connection.SetDeadline(time.Now().Add(time.Second)))

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, server.URL+"/auth/sessions/whoami", nil)
	require.NoError(t, err)
	require.NoError(t, request.WriteProxy(connection))
	response, err := http.ReadResponse(bufio.NewReader(connection), request)
	require.NoError(t, err)
	require.NoError(t, response.Body.Close())
	assert.Equal(t, http.StatusNotFound, response.StatusCode)
	assert.Empty(t, response.Header.Get("Location"))
	assert.Zero(t, calls.Load())
}

func TestRouterRejectsPrivateSlowBodyWithoutDraining(t *testing.T) {
	t.Parallel()

	for _, test := range []struct{ name, framing string }{
		{name: "declared", framing: "Content-Length: 65536\r\n\r\nx"},
		{name: "chunked", framing: "Transfer-Encoding: chunked\r\n\r\n10000\r\nx"},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			server, calls := routerFixture(t)

			ctx, cancel := context.WithTimeout(t.Context(), time.Second)
			defer cancel()

			var dialer net.Dialer

			connection, err := dialer.DialContext(ctx, "tcp", server.Listener.Addr().String())
			require.NoError(t, err)

			defer func() { require.NoError(t, connection.Close()) }()

			require.NoError(t, connection.SetDeadline(time.Now().Add(time.Second)))
			_, err = fmt.Fprint(connection, "POST /auth/admin/identities HTTP/1.1\r\n"+
				"Host: cms.example.test\r\n"+test.framing)
			require.NoError(t, err)
			response, err := http.ReadResponse(bufio.NewReader(connection), nil)
			require.NoError(t, err)
			require.NoError(t, response.Body.Close())
			assert.Equal(t, http.StatusNotFound, response.StatusCode)
			assert.True(t, response.Close)
			assert.Zero(t, calls.Load())
		})
	}
}
