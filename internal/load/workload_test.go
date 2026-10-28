package load_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/load"
)

func TestWorkloadRejectsInvalidDuration(t *testing.T) {
	t.Parallel()

	for _, seconds := range []int{-1, 0, 61} {
		_, err := load.RunWorkload(t.Context(), http.DefaultClient, "http://127.0.0.1", seconds)
		require.Error(t, err)
	}
}

func TestWorkloadReportsRealHTTPFailure(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		writer.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer server.Close()

	result, err := load.RunWorkload(t.Context(), server.Client(), server.URL, 1)
	require.Error(t, err)
	assert.Equal(t, 100, result.Requests)
	assert.Equal(t, 100, result.Failures)
	assert.Zero(t, result.Successful)
	assert.Equal(t, 100, result.Latency.Count)
	assert.LessOrEqual(t, result.MaximumConcurrent, int32(20))
}

func TestWorkloadCancellationUsesVirtualTime(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		cancel()

		started := time.Now()
		_, err := load.RunWorkload(ctx, http.DefaultClient, "http://127.0.0.1", 1)
		require.ErrorIs(t, err, context.Canceled)
		assert.Equal(t, time.Duration(0), time.Since(started))
	})
}

func TestWorkloadValidatesRealMixedHTTP(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		time.Sleep(time.Millisecond)

		body := completeLocaleResponse

		switch request.URL.Path {
		case "/health/live":
			body = `{"status":"live"}`
		case "/health/ready":
			body = `{"status":"ready"}`
		}

		_, err := io.WriteString(writer, body)
		assert.NoError(t, err)
	}))
	defer server.Close()

	result, err := load.RunWorkload(t.Context(), server.Client(), server.URL, 1)
	require.NoError(t, err)
	assert.Equal(t, 100, result.Successful)
	assert.Equal(t, 100, result.CompletedInWindow)
	assert.Zero(t, result.Failures)
	assert.LessOrEqual(t, result.MaximumConcurrent, int32(20))
	assert.Positive(t, result.MaximumConcurrent)
	assert.InDelta(t, 100, result.AchievedPerSecond, 1)
}
