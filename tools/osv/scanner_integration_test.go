//go:build securityintegration

package osv_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestRealOSVScannerDetectsKnownVulnerableManifest(t *testing.T) {
	t.Parallel()

	output, err := scanManifest(t, "v0.3.7")
	failure, found := errors.AsType[*exec.ExitError](err)

	if !found || failure.ExitCode() != 1 {
		t.Fatalf("expected OSV finding exit1, got %v", err)
	}

	if !bytes.Contains(output, []byte("GO-2022-1059")) {
		t.Fatal("real database did not report the known x/text advisory")
	}

	assertManifestPackages(t, output)
}

func TestRealOSVScannerAcceptsFixedManifest(t *testing.T) {
	t.Parallel()

	output, err := scanManifest(t, "v0.44.0")
	if err != nil {
		t.Fatalf("fixed manifest failed real OSV scan: %v", err)
	}

	assertManifestPackages(t, output)

	if bytes.Contains(output, []byte(`"vulnerabilities"`)) {
		t.Fatal("fixed fixture unexpectedly contains vulnerability findings")
	}
}

func scanManifest(t *testing.T, version string) ([]byte, error) {
	t.Helper()

	root := t.TempDir()
	manifest := filepath.Join(root, "go.mod")
	body := "module example.test/osv-fixture\n\nrequire golang.org/x/text " + version + "\n"

	err := os.WriteFile(manifest, []byte(body), 0o600)
	if err != nil {
		t.Fatal(err)
	}

	command := exec.CommandContext(t.Context(), "go", "tool", "-modfile=go.mod", "osv-scanner",
		"scan", "source", "--format=json", "--all-packages", "--no-call-analysis=all", "--no-resolve",
		"--config=policy.toml", "-L", manifest)

	var diagnostic bytes.Buffer

	command.Stderr = &diagnostic
	output, scanErr := command.Output()

	if strings.Contains(diagnostic.String(), "no such tool") {
		t.Fatal("pinned OSV scanner is not installed in the tool module")
	}

	if scanErr != nil {
		return output, fmt.Errorf("real OSV fixture: %w", scanErr)
	}

	return output, nil
}

func assertManifestPackages(t *testing.T, output []byte) {
	t.Helper()

	var report struct {
		Results []struct {
			Packages []struct {
				Package struct {
					Name string `json:"name"`
				} `json:"package"`
			} `json:"packages"`
		} `json:"results"`
	}

	err := json.Unmarshal(output, &report)
	if err != nil || len(report.Results) != 1 || len(report.Results[0].Packages) != 1 ||
		report.Results[0].Packages[0].Package.Name != "golang.org/x/text" {
		t.Fatal("real scanner did not return the expected nonempty package inventory")
	}
}
