package transport

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"time"

	"github.com/RevoTale/cms-go/internal/transport/requestmeta"
)

// ServerSettings makes request and shutdown deadlines explicit at the process boundary.
type ServerSettings struct {
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	ShutdownTimeout time.Duration
}

// Server owns the listener lifecycle and drains readiness before terminating HTTP requests.
type Server struct {
	http     *http.Server
	health   *Health
	shutdown time.Duration
}

type serverSettingsError struct{}

func (serverSettingsError) Error() string { return "invalid HTTP server settings" }

// NewServer builds bounded HTTP transport without opening a listener or starting goroutines.
func NewServer(handler http.Handler, health *Health, settings ServerSettings) (*Server, error) {
	const (
		headerTimeout      = 5 * time.Second
		idleTimeout        = 30 * time.Second
		maximumHeaderBytes = 8 * 1024
	)

	if handler == nil || health == nil || settings.ReadTimeout <= 0 ||
		settings.WriteTimeout <= 0 || settings.ShutdownTimeout <= 0 {
		return nil, serverSettingsError{}
	}

	var server http.Server

	server.Handler = requestmeta.Wrap(handler)
	server.ReadHeaderTimeout = min(headerTimeout, settings.ReadTimeout)
	server.ReadTimeout = settings.ReadTimeout
	server.WriteTimeout = settings.WriteTimeout
	server.IdleTimeout = idleTimeout
	server.MaxHeaderBytes = maximumHeaderBytes

	return &Server{http: &server, health: health, shutdown: settings.ShutdownTimeout}, nil
}

// Serve owns the supplied listener until failure or bounded graceful shutdown after cancellation.
func (server *Server) Serve(ctx context.Context, listener net.Listener) error {
	finished := make(chan error, 1)
	go func() { finished <- server.http.Serve(listener) }()

	select {
	case err := <-finished:
		return serveFailure(err)
	case <-ctx.Done():
		server.health.Drain()

		return server.stop(ctx, finished)
	}
}

func (server *Server) stop(parent context.Context, finished <-chan error) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(parent), server.shutdown)
	defer cancel()

	err := server.http.Shutdown(ctx)
	if err != nil {
		closeErr := server.http.Close()
		serveErr := serveFailure(<-finished)

		return fmt.Errorf("bounded API shutdown: %w", errors.Join(err, closeErr, serveErr))
	}

	return serveFailure(<-finished)
}

func serveFailure(err error) error {
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}

	return fmt.Errorf("serve API: %w", err)
}
