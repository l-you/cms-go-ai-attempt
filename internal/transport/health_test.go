package transport_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/RevoTale/cms-go/internal/transport"
)

func TestHealthLiveAndReady(t *testing.T) {
	t.Parallel()

	probe := &healthProbe{calls: atomic.Int64{}, failure: false}
	health := transport.NewHealth(probe, time.Second)
	live := healthResponse(t, health, "/health/live")
	assert.Equal(t, http.StatusOK, live.Code)
	assert.JSONEq(t, `{"status":"live"}`, live.Body.String())
	assert.Zero(t, probe.calls.Load())
	ready := healthResponse(t, health, "/health/ready")
	assert.Equal(t, http.StatusOK, ready.Code)
	assert.JSONEq(t, `{"status":"ready"}`, ready.Body.String())
	assert.EqualValues(t, 1, probe.calls.Load())
	assert.NotEmpty(t, ready.Header().Get("X-Request-ID"))
}

func TestHealthFailureAndDrain(t *testing.T) {
	t.Parallel()

	probe := &healthProbe{calls: atomic.Int64{}, failure: true}
	health := transport.NewHealth(probe, time.Second)
	response := healthResponse(t, health, "/health/ready")
	assert.Equal(t, http.StatusServiceUnavailable, response.Code)
	assert.JSONEq(t, `{"status":"not_ready"}`, response.Body.String())
	health.Drain()
	response = healthResponse(t, health, "/health/ready")
	assert.Equal(t, http.StatusServiceUnavailable, response.Code)
	assert.EqualValues(t, 1, probe.calls.Load(), "draining readiness must not contact storage")
	assert.Equal(t, http.StatusOK, healthResponse(t, health, "/health/live").Code)
}

type healthProbe struct {
	calls   atomic.Int64
	failure bool
}

func (probe *healthProbe) Ready(_ context.Context) error {
	probe.calls.Add(1)

	if probe.failure {
		return context.DeadlineExceeded
	}

	return nil
}

func healthResponse(t *testing.T, handler http.Handler, path string) *httptest.ResponseRecorder {
	t.Helper()

	request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil)
	request.Header.Set("X-Request-ID", "untrusted")

	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	return response
}
