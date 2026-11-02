//go:build integration

package ory_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAPIProtectedProviderCancellation(t *testing.T) {
	t.Parallel()

	for _, disconnect := range []bool{true, false} {
		name := "deadline"
		if disconnect {
			name = "disconnect"
		}

		t.Run(name, func(t *testing.T) {
			t.Parallel()

			fixture := startOryFixture(t)
			account := fixture.createPasswordIdentity(t)
			authenticated := fixture.loginNative(t, account)
			provider, entered, finished := stalledOryReply(t, fixture.publicURL)
			endpoint, _ := fixture.startAPIWithOrigin(t, provider.URL, cancellationSettings(disconnect)...)

			request, cancel := cancellableAPIViewer(t, endpoint, authenticated.token)
			defer cancel()

			completed := beginAPIRequest(request)

			awaitFixtureSignal(t, entered, fixtureCleanupTimeout, "actual native whoami did not reach the stalled response hop")

			if disconnect {
				cancel()
			}

			assertAPIRequestCompleted(t, completed, disconnect)

			awaitFixtureSignal(t, finished, cancellationObservationBudget(disconnect),
				"API cancellation did not close upstream HTTP work")
			fixture.assertSessionLogsRedacted(t, account, authenticated)
		})
	}
}

func stalledOryReply(t *testing.T, origin string) (*httptest.Server, <-chan struct{}, <-chan struct{}) {
	t.Helper()

	target, err := url.Parse(origin)
	require.NoError(t, err)

	var transport http.Transport

	transport.ResponseHeaderTimeout = fixtureHTTPTimeout
	t.Cleanup(transport.CloseIdleConnections)

	entered, finished := make(chan struct{}), make(chan struct{})
	proxy := httputil.NewSingleHostReverseProxy(target)
	proxy.Transport = &transport
	proxy.ModifyResponse = func(response *http.Response) error {
		close(entered)
		<-response.Request.Context().Done()
		close(finished)

		return response.Request.Context().Err()
	}
	proxy.ErrorHandler = func(writer http.ResponseWriter, _ *http.Request, _ error) {
		writer.WriteHeader(http.StatusBadGateway)
	}
	server := httptest.NewServer(proxy)
	t.Cleanup(server.Close)

	return server, entered, finished
}

func cancellableAPIViewer(t *testing.T, endpoint, token string) (*http.Request, context.CancelFunc) {
	t.Helper()

	ctx, cancel := context.WithTimeout(t.Context(), fixtureCleanupTimeout)

	request, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint+"/graphql",
		strings.NewReader(`{"query":"{viewer{id role}}"}`))
	if err != nil {
		cancel()
	}

	require.NoError(t, err)

	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Authorization", "Bearer "+token)

	return request, cancel
}

func awaitFixtureSignal(t *testing.T, signal <-chan struct{}, timeout time.Duration, message string) {
	t.Helper()

	select {
	case <-signal:
	case <-time.After(timeout):
		t.Fatal(message)
	}
}

type apiFixtureResult struct {
	reply fixtureReply
	err   error
}

func beginAPIRequest(request *http.Request) <-chan apiFixtureResult {
	completed := make(chan apiFixtureResult, 1)

	go func() {
		reply, err := sendFixtureRequest(request)
		completed <- apiFixtureResult{reply: reply, err: err}
	}()

	return completed
}

func assertAPIRequestCompleted(t *testing.T, completed <-chan apiFixtureResult, disconnect bool) {
	t.Helper()

	select {
	case result := <-completed:
		if disconnect {
			require.ErrorIs(t, result.err, context.Canceled)
		} else {
			require.NoError(t, result.err)
			assert.Equal(t, http.StatusOK, result.reply.status)
			assert.Contains(t, string(result.reply.body), `"code":"REQUEST_TIMEOUT"`)
		}
	case <-time.After(fixtureCleanupTimeout):
		t.Fatal("protected API request exceeded its cancellation budget")
	}
}

func cancellationSettings(disconnect bool) []string {
	if disconnect {
		return []string{"CMS_READ_TIMEOUT=10s", "CMS_ORY_TIMEOUT=5s"}
	}

	return []string{"CMS_READ_TIMEOUT=1s"}
}

func cancellationObservationBudget(disconnect bool) time.Duration {
	if disconnect {
		return time.Second
	}

	return fixtureCleanupTimeout
}
