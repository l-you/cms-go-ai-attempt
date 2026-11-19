//go:build securityintegration

package scan_test

import (
	"bytes"
	"errors"
	"path/filepath"
	"testing"

	"github.com/RevoTale/cms-go/tools/osv/gate"
	"github.com/RevoTale/cms-go/tools/osv/scan"
)

func TestRunRealScannerPreservesFindingsAndAppliesGate(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	writeFile(t, root, "go.mod", "module example.test/osv-fixture\n\nrequire golang.org/x/text v0.3.7\n")

	result, err := scan.Run(t.Context(), []string{filepath.Join(root, moduleFilename)}, "../go.mod", "../policy.toml")
	if !errors.Is(err, gate.ErrHighRisk) && !errors.Is(err, gate.ErrUnresolved) {
		t.Fatalf("expected actual blocked/unresolved advisory, got %v", err)
	}

	if result.ScannerExit != 1 || !bytes.Contains(result.Report, []byte("GO-2022-1059")) ||
		result.Summary.Sources != 1 || result.Summary.Packages != 1 {
		t.Fatal("real scan did not preserve findings and the complete fixture inventory")
	}
}

func TestRunRealScannerAcceptsFixedManifest(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	writeFile(t, root, "go.mod", "module example.test/osv-fixture\n\nrequire golang.org/x/text v0.44.0\n")

	result, err := scan.Run(t.Context(), []string{filepath.Join(root, moduleFilename)}, "../go.mod", "../policy.toml")
	if err != nil || result.ScannerExit != 0 || result.Summary.Sources != 1 || result.Summary.Packages != 1 {
		t.Fatalf("fixed real manifest gate failed: %+v %v", result.Summary, err)
	}
}

func TestRunRealScannerPreservesMissingAndEmptyManifestFailures(t *testing.T) {
	t.Parallel()

	for _, missing := range []bool{true, false} {
		t.Run(map[bool]string{true: "absent manifest", false: "empty manifest"}[missing], func(t *testing.T) {
			t.Parallel()

			root := t.TempDir()
			if !missing {
				writeFile(t, root, moduleFilename, "module example.test/empty\n")
			}

			result, err := scan.Run(t.Context(), []string{filepath.Join(root, moduleFilename)}, "../go.mod", "../policy.toml")
			if !errors.Is(err, gate.ErrScanner) || result.ScannerExit < 127 {
				t.Fatalf("native missing/empty failure became a finding or success: exit%d %v", result.ScannerExit, err)
			}
		})
	}
}
