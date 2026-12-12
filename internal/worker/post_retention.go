package worker

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/RevoTale/cms-go/internal/adapters/postgres"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/config"
	"github.com/RevoTale/cms-go/internal/core/jobs"
	"github.com/RevoTale/cms-go/internal/telemetry"
)

// RunPostRetention runs the private retention worker without contacting an identity provider.
func RunPostRetention(ctx context.Context, configuration config.Worker, logger *slog.Logger) error {
	if logger == nil {
		return errWorkerLogger
	}

	run := func(execution, heartbeat *postgres.WorkerConnection) error {
		var failures telemetry.JobFailures

		poller, err := composeRetentionPoller(configuration, execution, heartbeat, &failures)
		if err != nil {
			return err
		}

		return runReadyPoller(ctx, poller, &failures, logger)
	}

	return withWorkerConnections(ctx, configuration, retentionWorkerReady, run)
}

func retentionWorkerReady(ctx context.Context, connection *postgres.WorkerConnection) error {
	err := postgres.NewPostRetentionWorkerReadiness(connection.Conn()).Ready(ctx)
	if err != nil {
		return fmt.Errorf("verify retention worker role: %w", err)
	}

	return nil
}

func composeRetentionPoller(
	configuration config.Worker, execution, heartbeat *postgres.WorkerConnection, failures *telemetry.JobFailures,
) (*application.LocalJobPoller, error) {
	claimer := postgres.NewPostRetentionJobStore(execution.Conn())

	executor, err := application.NewPostRetentionExecutor(claimer)
	if err != nil {
		return nil, fmt.Errorf("compose retention executor: %w", err)
	}

	runner, err := application.NewLeaseRunner(
		executor, postgres.NewPostRetentionJobStore(heartbeat.Conn()), configuration.Grant,
	)
	if err != nil {
		return nil, fmt.Errorf("compose retention lease supervision: %w", err)
	}

	poller, err := application.NewLocalJobPoller(application.LocalJobPollerOptions{
		Kind: jobs.PrunePostAutosaves, Claimer: claimer, Runner: runner, Reporter: failures, Grant: configuration.Grant,
		IdleWait: configuration.IdleWait, ErrorWait: configuration.ErrorWait,
		StorageTimeout: configuration.StorageTimeout, ClaimTimeout: configuration.ClaimTimeout,
	})
	if err != nil {
		return nil, fmt.Errorf("compose retention polling: %w", err)
	}

	return poller, nil
}
