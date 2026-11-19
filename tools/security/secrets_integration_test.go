//go:build securityintegration

package security_test

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"os/exec"
	"strings"
	"testing"
)

func TestSecretScannerDetectsAndRedactsSyntheticToken(t *testing.T) {
	t.Parallel()

	fabricated := "ghp_" + (rand.Text() + rand.Text())[:36]
	command := exec.CommandContext(t.Context(), "go", "tool", "-modfile=go.mod", "gitleaks", "stdin",
		"--redact=100", "--no-banner", "--log-level=error", "--report-format=json", "--report-path=-",
		"--ignore-gitleaks-allow", "--gitleaks-ignore-path=/dev/null")
	command.Stdin = strings.NewReader("access = \"" + fabricated + "\" // gitleaks:allow\n")
	output, err := command.CombinedOutput()
	failure, found := errors.AsType[*exec.ExitError](err)

	if !found || failure.ExitCode() != 1 {
		t.Fatal("real scanner did not reject the fabricated token with exit1")
	}

	if strings.Contains(string(output), fabricated) {
		t.Fatal("scanner emitted an unredacted fabricated value")
	}

	var findings []struct {
		RuleID string `json:"ruleId"`
		Secret string `json:"secret"`
		Match  string `json:"match"`
	}

	err = json.Unmarshal(output, &findings)
	if err != nil || len(findings) == 0 {
		t.Fatal("scanner did not provide actual redacted findings")
	}

	for _, finding := range findings {
		if finding.RuleID != "github-pat" || finding.Secret != "REDACTED" || strings.Contains(finding.Match, "ghp_") {
			t.Fatal("scanner report does not satisfy exact token redaction")
		}
	}
}

func TestSecretScannerAcceptsOrdinarySource(t *testing.T) {
	t.Parallel()

	command := exec.CommandContext(t.Context(), "go", "tool", "-modfile=go.mod", "gitleaks", "stdin",
		"--redact=100", "--no-banner", "--log-level=error", "--report-format=json", "--report-path=-",
		"--ignore-gitleaks-allow", "--gitleaks-ignore-path=/dev/null")
	command.Stdin = strings.NewReader("package content\ntype ID uint16\n")

	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatal("scanner rejected ordinary source")
	}

	var findings []json.RawMessage

	err = json.Unmarshal(output, &findings)
	if err != nil || len(findings) != 0 {
		t.Fatal("clean scanner report is missing or contains findings")
	}
}
