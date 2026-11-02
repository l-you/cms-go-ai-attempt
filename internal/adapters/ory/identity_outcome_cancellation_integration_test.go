//go:build integration

package ory_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIdentityOutcomeNativeCancellationDoesNotInventSettlement(t *testing.T) {
	t.Parallel()

	fixture := startOryFixture(t)
	work := fixture.provisionWorkFor(t, 900*time.Millisecond)
	origin, entered := nativeBlockedCreateOrigin(t, fixture.adminURL)
	runner := supervisedIdentityOutcome(t, origin)

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	completed := make(chan error, 1)
	go func() { completed <- runner.Run(ctx, work.lease) }()

	select {
	case <-entered:
		cancel()
	case <-ctx.Done():
		t.Fatal("actual provider request never reached the blocking admission boundary")
	}

	select {
	case err := <-completed:
		require.ErrorIs(t, err, context.Canceled)
	case <-time.After(fixtureCleanupTimeout):
		t.Fatal("supervised outcome did not join canceled I/O")
	}

	var unchanged bool

	err := fixture.database.admin.QueryRow(t.Context(),
		"SELECT job.job_state = 2 AND job.error_class IS NULL AND job.finished_at IS NULL "+
			"AND attempt.outcome IS NULL AND attempt.finished_at IS NULL AND attempt.dispatched_at IS NOT NULL "+
			"AND job.attempt_count = 1 AND job.lease_owner = attempt.lease_owner "+
			"FROM jobs job JOIN job_attempts attempt ON attempt.job_id = job.id WHERE job.id = $1",
		work.lease.Snapshot().JobID.String()).Scan(&unchanged)
	require.NoError(t, err)
	assert.True(t, unchanged, "cancellation must leave marked ownership for expiry quarantine, not invent a result")

	_, found, err := directNativeOutcomeDirectory(t, fixture).Find(
		t.Context(), work.input.CommandID, work.input.Email)
	require.NoError(t, err)
	assert.False(t, found)
	assertNativeOutcomeNotClaimable(t, work)
}

func nativeBlockedCreateOrigin(t *testing.T, origin string) (string, <-chan struct{}) {
	t.Helper()

	target, err := url.Parse(origin)
	require.NoError(t, err)

	var transport http.Transport

	transport.ResponseHeaderTimeout = time.Second
	t.Cleanup(transport.CloseIdleConnections)

	var signaled sync.Once

	entered := make(chan struct{})
	proxy := httputil.NewSingleHostReverseProxy(target)
	proxy.Transport = &transport
	proxy.ErrorHandler = func(writer http.ResponseWriter, _ *http.Request, _ error) {
		writer.WriteHeader(http.StatusBadGateway)
	}
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.Method == http.MethodPost {
			_, readErr := io.Copy(io.Discard, request.Body)
			if readErr != nil {
				return
			}

			signaled.Do(func() { close(entered) })
			<-request.Context().Done()

			return
		}

		proxy.ServeHTTP(writer, request)
	}))
	t.Cleanup(server.Close)

	return server.URL, entered
}
