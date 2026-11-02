// Package worker composes private identity execution separately from the public API.
package worker

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/RevoTale/cms-go/internal/adapters/ory/admin"
	"github.com/RevoTale/cms-go/internal/adapters/postgres"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/config"
	"github.com/RevoTale/cms-go/internal/telemetry"
)

const workerConnections = 2

var errWorkerLogger = errors.New("worker logger is required")

type connectionError struct{ cause error }

func (connectionError) Error() string         { return "worker connection unavailable" }
func (connectionError) GoString() string      { return "worker connection unavailable" }
func (failure connectionError) Unwrap() error { return failure.cause }

// Run validates private authority before effects and owns resources until supervised work joins.
func Run(ctx context.Context, configuration config.Worker, logger *slog.Logger) error {
	if logger == nil {
		return errWorkerLogger
	}

	startup, cancel := context.WithTimeout(ctx, configuration.StartupTimeout)
	defer cancel()

	pool, err := postgres.OpenWorker(startup, configuration.DatabaseURL.Value(), workerConnections)
	if err != nil {
		return fmt.Errorf("initialize worker database: %w", err)
	}
	defer pool.Close()

	execution, err := pool.Acquire(startup)
	if err != nil {
		return fmt.Errorf("acquire worker execution connection: %w", connectionError{cause: err})
	}
	defer execution.Release()

	heartbeat, err := pool.Acquire(startup)
	if err != nil {
		return fmt.Errorf("acquire worker heartbeat connection: %w", connectionError{cause: err})
	}
	defer heartbeat.Release()

	err = postgres.NewIdentityWorkerReadiness(execution.Conn()).Ready(startup)
	if err != nil {
		return fmt.Errorf("verify worker authority: %w", err)
	}

	err = postgres.NewIdentityWorkerReadiness(heartbeat.Conn()).Ready(startup)
	if err != nil {
		return fmt.Errorf("verify heartbeat authority: %w", err)
	}

	cancel()

	directory, err := admin.NewDirectory(configuration.OryAdminOrigin.Value(), configuration.OryTimeout)
	if err != nil {
		return fmt.Errorf("compose private directory: %w", err)
	}
	defer directory.CloseIdleConnections()

	var failures telemetry.JobFailures

	poller, err := composePoller(configuration, directory,
		postgres.NewJobLeaseManager(execution.Conn()), postgres.NewJobLeaseManager(heartbeat.Conn()),
		postgres.NewJobClaimer(execution.Conn()), &failures)
	if err != nil {
		return err
	}

	logger.InfoContext(ctx, "worker.ready", "schema_version", postgres.SchemaVersion)

	err = runPoller(ctx, poller, &failures, logger)
	if err != nil {
		return err
	}

	logger.InfoContext(context.WithoutCancel(ctx), "worker.stopped")

	return nil
}

func runPoller(
	ctx context.Context, poller *application.IdentityPoller, failures *telemetry.JobFailures, logger *slog.Logger,
) error {
	completed := make(chan error, 1)
	go func() { completed <- poller.Run(ctx) }()

	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	for {
		select {
		case err := <-completed:
			failures.Flush(context.WithoutCancel(ctx), logger)

			if ctx.Err() != nil && errors.Is(err, ctx.Err()) {
				return nil
			}

			return err
		case <-ticker.C:
			failures.Flush(ctx, logger)
		}
	}
}
