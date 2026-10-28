package transport_test

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/transport"
)

func TestServerGracefulShutdown(t *testing.T) {
	t.Parallel()

	entered := make(chan struct{})
	release := make(chan struct{})
	handler := http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		close(entered)

		select {
		case <-release:
			_, err := io.WriteString(writer, "complete")
			assert.NoError(t, err)
		case <-request.Context().Done():
			t.Error("graceful shutdown canceled an unfinished request")
		}
	})
	fixture := startServer(t, handler, time.Second)
	results := make(chan serverRequestResult, 1)

	go serverRequest(t.Context(), fixture.url, results)

	<-entered
	fixture.cancel()
	assert.Eventually(t, func() bool {
		return healthResponse(t, fixture.health, "/health/ready").Code == http.StatusServiceUnavailable
	}, time.Second, time.Millisecond)
	close(release)

	result := <-results
	require.NoError(t, result.failure)
	assert.Equal(t, "complete", result.body)
	<-fixture.done
	require.NoError(t, fixture.failure)
}

func TestServerForcesBoundedShutdown(t *testing.T) {
	t.Parallel()

	entered := make(chan struct{})
	released := make(chan struct{})
	handler := http.HandlerFunc(func(_ http.ResponseWriter, request *http.Request) {
		close(entered)
		<-request.Context().Done()
		close(released)
	})
	fixture := startServer(t, handler, time.Millisecond)
	results := make(chan serverRequestResult, 1)

	go serverRequest(t.Context(), fixture.url, results)

	<-entered
	fixture.cancel()
	<-fixture.done
	require.ErrorIs(t, fixture.failure, context.DeadlineExceeded)
	<-released

	result := <-results
	require.Error(t, result.failure)
}

type serverFixture struct {
	url     string
	health  *transport.Health
	cancel  context.CancelFunc
	done    chan struct{}
	failure error
}

func startServer(t *testing.T, handler http.Handler, shutdown time.Duration) *serverFixture {
	t.Helper()

	var listen net.ListenConfig

	listener, err := listen.Listen(t.Context(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)

	health := transport.NewHealth(&healthProbe{calls: atomic.Int64{}, failure: false}, time.Second)
	server, err := transport.NewServer(handler, health, transport.ServerSettings{
		ReadTimeout: time.Second, WriteTimeout: time.Second, ShutdownTimeout: shutdown,
	})
	require.NoError(t, err)

	ctx, cancel := context.WithCancel(t.Context())

	fixture := &serverFixture{
		url: "http://" + listener.Addr().String(), health: health, cancel: cancel,
		done: make(chan struct{}), failure: nil,
	}
	go func() {
		fixture.failure = server.Serve(ctx, listener)
		close(fixture.done)
	}()

	t.Cleanup(func() {
		cancel()

		const cleanupDeadline = 2 * time.Second

		select {
		case <-fixture.done:
		case <-time.After(cleanupDeadline):
			t.Error("server did not stop within cleanup deadline")
		}
	})

	return fixture
}

type serverRequestResult struct {
	body    string
	failure error
}

func serverRequest(parent context.Context, url string, results chan<- serverRequestResult) {
	const requestDeadline = 5 * time.Second

	ctx, cancel := context.WithTimeout(parent, requestDeadline)
	defer cancel()

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		results <- serverRequestResult{body: "", failure: err}

		return
	}

	result, err := http.DefaultClient.Do(request)
	if err != nil {
		results <- serverRequestResult{body: "", failure: err}

		return
	}

	body, readErr := io.ReadAll(result.Body)

	closeErr := result.Body.Close()
	results <- serverRequestResult{body: string(body), failure: errors.Join(readErr, closeErr)}
}
