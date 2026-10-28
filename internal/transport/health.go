// Package transport owns bounded HTTP process lifecycle and maps local readiness into HTTP status.
package transport

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/transport/requestmeta"
)

// Health keeps process liveness independent of the bounded local storage/schema readiness probe.
type Health struct {
	probe    application.Readiness
	timeout  time.Duration
	draining atomic.Bool
}

// NewHealth composes a readiness port without querying providers or starting background work.
func NewHealth(probe application.Readiness, timeout time.Duration) *Health {
	var health Health

	health.probe = probe
	health.timeout = timeout

	return &health
}

// Drain makes all subsequent readiness checks fail before storage access.
func (health *Health) Drain() { health.draining.Store(true) }

// ServeHTTP emits only public health status; underlying storage diagnostics stay private.
func (health *Health) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	ctx := request.Context()
	request = requestmeta.Begin(writer, request)
	writer.Header().Set("Content-Type", "application/json")
	writer.Header().Set("Cache-Control", "no-store")

	if request.Method != http.MethodGet && request.Method != http.MethodHead {
		writer.Header().Set("Allow", "GET, HEAD")
		writeHealth(writer, http.StatusMethodNotAllowed, `{"status":"method_not_allowed"}`)

		return
	}

	switch request.URL.Path {
	case "/health/live":
		writeHealth(writer, http.StatusOK, `{"status":"live"}`)
	case "/health/ready":
		if health.ready(ctx) {
			writeHealth(writer, http.StatusOK, `{"status":"ready"}`)

			return
		}

		writeHealth(writer, http.StatusServiceUnavailable, `{"status":"not_ready"}`)
	default:
		writeHealth(writer, http.StatusNotFound, `{"status":"not_found"}`)
	}
}

func (health *Health) ready(ctx context.Context) bool {
	if health.draining.Load() || health.probe == nil || health.timeout <= 0 {
		return false
	}

	bounded, cancel := context.WithTimeout(ctx, health.timeout)
	defer cancel()

	err := health.probe.Ready(bounded)

	return err == nil && !health.draining.Load()
}

func writeHealth(writer http.ResponseWriter, status int, body string) {
	writer.WriteHeader(status)

	_, err := io.WriteString(writer, body)
	if err != nil {
		slog.Debug("http.health_write_failed", "request_id", writer.Header().Get("X-Request-ID"))
	}
}
