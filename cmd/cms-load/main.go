// Command cms-load runs the fixed local-only API feasibility workload.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/RevoTale/cms-go/internal/load"
)

const probeDeadline = 90 * time.Second

const outputFailureExit = 2
const reportPermissions = 0o600

func main() {
	err := run()
	if err != nil {
		_, writeErr := fmt.Fprintln(os.Stderr, err)
		if writeErr != nil {
			os.Exit(outputFailureExit)
		}

		os.Exit(1)
	}
}

func run() error {
	parent, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	ctx, cancel := context.WithTimeout(parent, probeDeadline)
	defer cancel()

	report, runErr := load.RunProbe(ctx, os.Getenv("DATABASE_URL"))

	writeErr := writeReport(report)

	return errors.Join(runErr, writeErr)
}

func writeReport(report load.Report) error {
	encoded, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return fmt.Errorf("encode resource report: %w", err)
	}

	encoded = append(encoded, '\n')

	err = saveReport(encoded)
	if err != nil {
		return fmt.Errorf("write resource report: %w", err)
	}

	_, err = os.Stdout.Write(encoded)
	if err != nil {
		return fmt.Errorf("print resource report: %w", err)
	}

	return nil
}

func saveReport(encoded []byte) error {
	root, err := os.OpenRoot("docs/reports")
	if err != nil {
		return fmt.Errorf("open report root: %w", err)
	}

	writeErr := root.WriteFile("p02-resource.json", encoded, reportPermissions)

	closeErr := root.Close()
	if writeErr != nil || closeErr != nil {
		return fmt.Errorf("save resource report: %w", errors.Join(writeErr, closeErr))
	}

	return nil
}
