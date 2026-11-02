// Command cms-worker runs private durable identity work without a public listener.
package main

import (
	"context"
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

	configuration, err := config.LoadWorker(os.Environ())
	if err != nil {
		logger.Error("worker.configuration_failed", "error", err.Error())

		return 1
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	stopMemory := observeMemory(ctx, logger)
	defer stopMemory()

	err = worker.Run(ctx, configuration, logger)
	if err != nil {
		logger.Error("worker.failed", "error", err.Error())

		return 1
	}

	return 0
}
