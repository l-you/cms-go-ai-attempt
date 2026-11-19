// Command check scans the complete CMS dependency inventory and enforces its severity policy.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"runtime"
	"time"

	"github.com/RevoTale/cms-go/tools/osv/gate"
	"github.com/RevoTale/cms-go/tools/osv/scan"
)

const (
	scanBudget      = 5 * time.Minute
	exitToolFailure = 2
)

func main() { os.Exit(exitCode()) }

func exitCode() int {
	repository := flag.String("source", "../..", "CMS-Go source repository")

	flag.Parse()

	ctx, stop := context.WithTimeout(context.Background(), scanBudget)
	defer stop()

	manifests, err := scan.Inventory(ctx, *repository)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)

		return exitToolFailure
	}

	result, scanErr := scan.Run(ctx, manifests, "go.mod", "policy.toml")
	envelope := struct {
		GoVersion  string      `json:"goVersion"`
		ObservedAt time.Time   `json:"observedAt"`
		Manifests  []string    `json:"manifests"`
		Result     scan.Result `json:"result"`
	}{GoVersion: runtime.Version(), ObservedAt: time.Now().UTC(), Manifests: manifests, Result: result}

	err = json.NewEncoder(os.Stdout).Encode(envelope)
	if err != nil {
		fmt.Fprintln(os.Stderr, "cannot write dependency scan report")

		return exitToolFailure
	}

	if scanErr == nil {
		return 0
	}

	fmt.Fprintln(os.Stderr, scanErr)

	if errors.Is(scanErr, gate.ErrScanner) || errors.Is(scanErr, gate.ErrReport) {
		return exitToolFailure
	}

	return 1
}
