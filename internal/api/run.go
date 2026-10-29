// Package api composes the public API process without exposing worker/provider administration.
package api

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"time"

	"github.com/RevoTale/cms-go/internal/adapters/postgres"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/config"
	"github.com/RevoTale/cms-go/internal/transport"
	"github.com/RevoTale/cms-go/internal/transport/graphql"
)

// Run verifies storage/schema before binding and owns all API resources until bounded shutdown.
func Run(ctx context.Context, configuration config.Config, logger *slog.Logger) error {
	pool, err := postgres.Open(ctx, configuration.DatabaseURL.Value(), configuration.PoolMaxConnections)
	if err != nil {
		return fmt.Errorf("initialize API database: %w", err)
	}
	defer pool.Close()

	readiness := postgres.NewReadiness(pool)

	err = verifyStartup(ctx, readiness)
	if err != nil {
		return err
	}

	locales := application.NewLocales(postgres.NewLocaleReader(pool))

	server, err := composeServer(configuration, locales, readiness, logger)
	if err != nil {
		return err
	}

	var listen net.ListenConfig

	listener, err := listen.Listen(ctx, "tcp", configuration.ListenAddress)
	if err != nil {
		return fmt.Errorf("bind API listener: %w", err)
	}

	logger.InfoContext(ctx, "api.listening", "address", listener.Addr().String(), "schema_version", postgres.SchemaVersion)

	err = server.Serve(ctx, listener)
	if err != nil {
		return fmt.Errorf("run API HTTP service: %w", err)
	}

	logger.InfoContext(context.WithoutCancel(ctx), "api.stopped")

	return nil
}

func verifyStartup(ctx context.Context, readiness application.Readiness) error {
	const deadline = 3 * time.Second

	bounded, cancel := context.WithTimeout(ctx, deadline)
	defer cancel()

	err := readiness.Ready(bounded)
	if err != nil {
		return fmt.Errorf("verify API schema: %w", err)
	}

	return nil
}

func composeServer(
	configuration config.Config, locales *application.Locales, readiness application.Readiness, logger *slog.Logger,
) (*transport.Server, error) {
	const (
		readinessTimeout = time.Second
		readTimeout      = 5 * time.Second
		shutdownTimeout  = 5 * time.Second
	)

	endpoint, err := graphql.NewHandler(locales, graphql.Options{
		Auth: nil, SessionBudget: nil,
		Limits: configuration.Limits, Introspection: configuration.Environment != config.Production, Logger: logger,
	})
	if err != nil {
		return nil, fmt.Errorf("compose GraphQL: %w", err)
	}

	health := transport.NewHealth(readiness, readinessTimeout)
	router := http.NewServeMux()
	router.Handle("/graphql", endpoint)
	router.Handle("/health/", health)

	server, err := transport.NewServer(router, health, transport.ServerSettings{
		ReadTimeout: readTimeout, ShutdownTimeout: shutdownTimeout,
		WriteTimeout: max(configuration.Limits.ReadTimeout, configuration.Limits.WriteTimeout) + readTimeout,
	})
	if err != nil {
		return nil, fmt.Errorf("compose HTTP server: %w", err)
	}

	return server, nil
}
