//go:build securityintegration

package security_test

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestRealScannerRejectsKnownReachableVulnerability(t *testing.T) {
	t.Parallel()

	fixture := scannerFixture(t, "v0.3.7")
	output, err := scanFixture(t, fixture)
	failure, found := errors.AsType[*exec.ExitError](err)

	if !found || failure.ExitCode() != 3 {
		t.Fatalf("expected actual finding exit3; got %v\n%s", err, output)
	}

	for _, evidence := range []string{"GO-2022-1059", "ParseAcceptLanguage", "Your code is affected by"} {
		if !strings.Contains(output, evidence) {
			t.Fatalf("missing finding evidence %q\n%s", evidence, output)
		}
	}
}

func TestRealScannerAcceptsFixedEquivalent(t *testing.T) {
	t.Parallel()

	fixture := scannerFixture(t, "v0.44.0")

	output, err := scanFixture(t, fixture)
	if err != nil {
		t.Fatalf("fixed equivalent failed: %v\n%s", err, output)
	}

	if !strings.Contains(output, "No vulnerabilities found.") {
		t.Fatalf("missing clean scan result\n%s", output)
	}
}

func scannerFixture(t *testing.T, version string) string {
	t.Helper()

	root := t.TempDir()
	module := "module example.test/cms-security-fixture\n\ngo 1.27.3\n\nrequire golang.org/x/text " + version + "\n"
	source := "package main\nimport \"golang.org/x/text/language\"\n" +
		"func main() { _, _, _ = language.ParseAcceptLanguage(\"en\") }\n"

	writeFixture(t, filepath.Join(root, "go.mod"), module)
	writeFixture(t, filepath.Join(root, "main.go"), source)

	command := exec.CommandContext(t.Context(), "go", "mod", "tidy")
	command.Dir = root

	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("prepare real scanner fixture: %v\n%s", err, output)
	}

	return root
}

func scanFixture(t *testing.T, root string) (string, error) {
	t.Helper()

	command := exec.CommandContext(t.Context(), "go", "tool", "-modfile=go.mod",
		"govulncheck", "-C", root, "-format=text", "-show=version,traces", "./...")
	output, err := command.CombinedOutput()

	return string(output), err
}

func writeFixture(t *testing.T, path, body string) {
	t.Helper()

	err := os.WriteFile(path, []byte(body), 0o600)
	if err != nil {
		t.Fatal(err)
	}
}
