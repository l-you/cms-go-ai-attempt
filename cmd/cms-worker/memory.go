package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/RevoTale/cms-go/internal/telemetry"
)

func observeMemory(parent context.Context, logger *slog.Logger) func() {
	ctx, cancel := context.WithCancel(parent)
	notifications := make(chan os.Signal, 1)
	done := make(chan struct{})

	signal.Notify(notifications, syscall.SIGUSR1)

	go func() {
		defer close(done)

		for {
			select {
			case <-ctx.Done():
				return
			case <-notifications:
				logger.InfoContext(ctx, "worker.memory", "snapshot", telemetry.CaptureMemory())
			}
		}
	}()

	return func() {
		signal.Stop(notifications)
		cancel()
		<-done
	}
}
