package scan

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"

	"github.com/RevoTale/cms-go/tools/osv/gate"
)

// Result retains the original structured scanner report alongside the gate summary.
type Result struct {
	ScannerExit int             `json:"scannerExit"`
	Summary     gate.Summary    `json:"summary"`
	Report      json.RawMessage `json:"report,omitempty"`
}

// Run invokes the pinned module's scanner without executing scanned package code.
// Callers supply owned tool/config files and the explicit Inventory or owned test manifests.
func Run(ctx context.Context, manifests []string, module, policy string) (Result, error) {
	fixedArguments := []string{"tool", "-modfile=" + module, "osv-scanner", "scan", "source", "--format=json",
		"--all-packages", "--all-vulns", "--no-call-analysis=all", "--no-resolve", "--config=" + policy}
	arguments := make([]string, 0, len(fixedArguments)+2*len(manifests))
	arguments = append(arguments, fixedArguments...)

	for _, manifest := range manifests {
		arguments = append(arguments, "-L", manifest)
	}

	if len(manifests) == 0 {
		return Result{}, ErrInventory
	}

	command := exec.CommandContext(ctx, "go", arguments...)
	output, err := command.Output()
	code := 0

	if err != nil {
		failure, exited := errors.AsType[*exec.ExitError](err)
		if !exited {
			var empty gate.Summary

			return Result{ScannerExit: -1, Summary: empty, Report: nil},
				fmt.Errorf("%w: %w", gate.ErrScanner, err)
		}

		code = failure.ExitCode()
	}

	summary, gateErr := gate.Assess(bytes.NewReader(output), code, manifests)
	result := Result{ScannerExit: code, Summary: summary, Report: nil}

	if json.Valid(output) {
		result.Report = output
	}

	if gateErr != nil {
		return result, fmt.Errorf("dependency gate: %w", gateErr)
	}

	return result, nil
}
