// Command cms-api starts the current read-only API with strict configuration and bounded shutdown.
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/RevoTale/cms-go/internal/api"
	"github.com/RevoTale/cms-go/internal/config"
)

func main() { os.Exit(exitCode()) }

func exitCode() int {
	configureRuntime()

	logger := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	slog.SetDefault(logger)

	configuration, err := config.Load(os.Environ())
	if err != nil {
		logger.Error("api.configuration_failed", "error", err.Error())

		return 1
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	stopMemory := observeMemory(ctx, logger)
	defer stopMemory()

	err = api.Run(ctx, configuration, logger)
	if err != nil {
		logger.Error("api.failed", "error", err.Error())

		return 1
	}

	return 0
}
