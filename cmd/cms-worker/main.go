// Command cms-worker runs private durable jobs without a public listener.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/RevoTale/cms-go/internal/config"
	"github.com/RevoTale/cms-go/internal/worker"
)

func main() { os.Exit(exitCode()) }

func exitCode() int {
	logger := slog.New(slog.NewJSONHandler(os.Stderr, nil))

	configuration, execute, err := workerCommand(os.Args[1:], os.Environ())
	if err != nil {
		logger.Error("worker.configuration_failed", "error", err.Error())

		return 1
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	stopMemory := observeMemory(ctx, logger)
	defer stopMemory()

	err = execute(ctx, configuration, logger)
	if err != nil {
		logger.Error("worker.failed", "error", err.Error())

		return 1
	}

	return 0
}

type workerExecution func(context.Context, config.Worker, *slog.Logger) error

var errWorkerCommand = errors.New("invalid worker command")

func workerCommand(arguments, environment []string) (config.Worker, workerExecution, error) {
	if len(arguments) == 0 {
		configuration, err := config.LoadWorker(environment)
		if err != nil {
			return config.Worker{}, nil, fmt.Errorf("load worker configuration: %w", err)
		}

		return configuration, worker.Run, nil
	}

	if len(arguments) == 1 && arguments[0] == "retention" {
		configuration, err := config.LoadPostRetentionWorker(environment)
		if err != nil {
			return config.Worker{}, nil, fmt.Errorf("load retention configuration: %w", err)
		}

		return configuration, worker.RunPostRetention, nil
	}

	if len(arguments) == 1 && arguments[0] == "media" {
		configuration, err := config.LoadMediaWorker(environment)
		if err != nil {
			return config.Worker{}, nil, fmt.Errorf("load media configuration: %w", err)
		}

		return configuration, worker.RunMedia, nil
	}

	return config.Worker{}, nil, errWorkerCommand
}
