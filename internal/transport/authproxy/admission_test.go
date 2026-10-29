package authproxy_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/transport/authproxy"
)

func TestGatewayAdmissionRejectsRequest21AndRecovers(t *testing.T) {
	t.Parallel()

	const active = 20

	started, ended := make(chan struct{}, active), make(chan struct{}, active)

	var blocking atomic.Bool

	blocking.Store(true)

	provider := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if blocking.Load() {
			started <- struct{}{}

			<-request.Context().Done()

			ended <- struct{}{}

			return
		}

		writer.Header().Set("Content-Type", "application/json")
		_, err := writer.Write([]byte("{}"))
		assert.NoError(t, err)
	}))
	t.Cleanup(provider.Close)

	endpoint, err := authproxy.NewHandler(authproxy.Options{
		UpstreamOrigin: provider.URL, PublicOrigin: gatewayOrigin, Timeout: 5 * time.Second,
	})
	require.NoError(t, err)
	t.Cleanup(endpoint.CloseIdleConnections)

	server := httptest.NewServer(endpoint)
	t.Cleanup(server.Close)

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	results := startGatewayCalls(ctx, t, server.Client(), server.URL, active)
	awaitGatewaySignals(t, started, active)

	status, _, _ := gatewayResponse(t, server, http.MethodGet, "/auth/sessions/whoami", "", "")
	assert.Equal(t, http.StatusTooManyRequests, status)

	blocking.Store(false)
	cancel()

	for range active {
		select {
		case callErr := <-results:
			require.ErrorIs(t, callErr, context.Canceled)
		case <-time.After(time.Second):
			t.Fatal("canceled gateway client did not finish")
		}
	}

	awaitGatewaySignals(t, ended, active)
	assert.Eventually(t, func() bool {
		return gatewayProbe(t.Context(), server.Client(), server.URL)
	}, time.Second, 10*time.Millisecond, "admission slots must recover after cancellation")
}

func startGatewayCalls(
	ctx context.Context, t *testing.T, client *http.Client, address string, count int,
) <-chan error {
	t.Helper()

	results := make(chan error, count)

	for range count {
		request, err := http.NewRequestWithContext(ctx, http.MethodGet, address+"/auth/sessions/whoami", nil)
		require.NoError(t, err)

		go func() {
			response, requestErr := client.Do(request)
			if response != nil {
				requestErr = errors.Join(requestErr, response.Body.Close())
			}

			results <- requestErr
		}()
	}

	return results
}

func awaitGatewaySignals(t *testing.T, signals <-chan struct{}, count int) {
	t.Helper()

	deadline := time.NewTimer(2 * time.Second)
	defer deadline.Stop()

	for range count {
		select {
		case <-signals:
		case <-deadline.C:
			t.Fatal("actual provider did not reach the expected request state")
		}
	}
}

func gatewayProbe(parent context.Context, client *http.Client, address string) bool {
	ctx, cancel := context.WithTimeout(parent, 100*time.Millisecond)
	defer cancel()

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address+"/auth/sessions/whoami", nil)
	if err != nil {
		return false
	}

	response, err := client.Do(request)
	if err != nil {
		return false
	}

	closeErr := response.Body.Close()

	return closeErr == nil && response.StatusCode == http.StatusOK
}
