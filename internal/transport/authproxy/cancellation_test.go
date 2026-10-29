package authproxy_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/transport/authproxy"
)

func TestGatewayCallerDisconnectCancelsActualProvider(t *testing.T) {
	t.Parallel()

	started, ended := make(chan struct{}), make(chan struct{})
	provider := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, request *http.Request) {
		close(started)
		<-request.Context().Done()
		close(ended)
	}))
	t.Cleanup(provider.Close)

	server := gatewayServer(t, provider.URL)

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, server.URL+"/auth/sessions/whoami", nil)
	require.NoError(t, err)

	result := make(chan error, 1)

	go func() {
		response, requestErr := server.Client().Do(request)
		if response != nil {
			requestErr = errors.Join(requestErr, response.Body.Close())
		}

		result <- requestErr
	}()

	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("provider did not receive the actual request")
	}

	cancel()

	select {
	case err = <-result:
		require.ErrorIs(t, err, context.Canceled)
	case <-time.After(time.Second):
		t.Fatal("caller did not stop after cancellation")
	}

	select {
	case <-ended:
	case <-time.After(time.Second):
		t.Fatal("provider did not observe caller cancellation")
	}
}

func TestGatewayDeadlineCancelsActualProviderBodyRead(t *testing.T) {
	t.Parallel()

	started, ended := make(chan struct{}), make(chan struct{})
	provider := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("Content-Type", "application/json")
		writer.Header().Set("Content-Length", "100")

		_, err := writer.Write([]byte("{"))
		if !assert.NoError(t, err) {
			return
		}

		err = http.NewResponseController(writer).Flush()
		if !assert.NoError(t, err) {
			return
		}

		close(started)
		<-request.Context().Done()
		close(ended)
	}))
	t.Cleanup(provider.Close)

	endpoint, err := authproxy.NewHandler(authproxy.Options{
		UpstreamOrigin: provider.URL, PublicOrigin: gatewayOrigin, Timeout: 200 * time.Millisecond,
	})
	require.NoError(t, err)
	t.Cleanup(endpoint.CloseIdleConnections)

	server := httptest.NewServer(endpoint)
	t.Cleanup(server.Close)

	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, server.URL+"/auth/sessions/whoami", nil)
	require.NoError(t, err)

	begun := time.Now()
	response, requestErr := server.Client().Do(request)

	if response != nil {
		require.NoError(t, response.Body.Close())
		assert.Equal(t, http.StatusBadGateway, response.StatusCode)
	} else {
		require.Error(t, requestErr)
	}

	assert.Less(t, time.Since(begun), time.Second)

	select {
	case <-started:
	default:
		t.Fatal("provider body read never began")
	}

	select {
	case <-ended:
	case <-time.After(time.Second):
		t.Fatal("provider body read did not observe the gateway deadline")
	}
}
