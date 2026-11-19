//go:build securityintegration

package security_test

import (
	"bytes"
	"compress/gzip"
	"crypto/rand"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"regexp/syntax"
	"strings"
	"testing"

	"github.com/pelletier/go-toml/v2"
)

type secretPolicy struct {
	Rules []struct {
		ID         string `toml:"id"`
		Allowlists []struct {
			Condition   string   `toml:"condition"`
			RegexTarget string   `toml:"regexTarget"`
			Paths       []string `toml:"paths"`
			Regexes     []string `toml:"regexes"`
		} `toml:"allowlists"`
	} `toml:"rules"`
}

func TestSecretPolicyRetainsDetectionInReviewedFiles(t *testing.T) {
	t.Parallel()

	body, err := os.ReadFile("../../.gitleaks.toml")
	if err != nil {
		t.Fatal(err)
	}

	var policy secretPolicy

	err = toml.Unmarshal(body, &policy)
	if err != nil || len(policy.Rules) != 1 || policy.Rules[0].ID != "generic-api-key" {
		t.Fatal("expected a single rule-scoped reviewed policy")
	}

	for _, allowance := range policy.Rules[0].Allowlists {
		path, known := reviewedFile(t, allowance.Condition, allowance.RegexTarget, allowance.Paths, allowance.Regexes)
		checkReviewedFile(t, path, known)
	}
}

func TestSecretPolicyDetectsRedactedTokenInsideGzip(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	writeFixture(t, filepath.Join(root, "go.mod"), "module example.test/leaks-fixture\n")

	var compressed bytes.Buffer

	writer := gzip.NewWriter(&compressed)

	_, err := writer.Write([]byte("access = \"ghp_" + (rand.Text() + rand.Text())[:36] + "\"\n"))
	if err != nil {
		t.Fatal(err)
	}

	err = writer.Close()
	if err != nil {
		t.Fatal(err)
	}

	err = os.WriteFile(filepath.Join(root, "candidate.txt.gz"), compressed.Bytes(), 0o600)
	if err != nil {
		t.Fatal(err)
	}

	assertPolicyScan(t, root, true)
}

func reviewedFile(t *testing.T, condition, target string, paths, expressions []string) (string, []string) {
	t.Helper()

	if condition != "AND" || target != "line" || len(paths) != 1 {
		t.Fatal("allowance must combine the exact path and full line")
	}

	path := exactLiteral(t, paths[0])
	if !fs.ValidPath(path) || len(expressions) == 0 {
		t.Fatal("invalid reviewed source path or empty allowance")
	}

	known := make([]string, 0, len(expressions))
	for _, expression := range expressions {
		known = append(known, exactLiteral(t, expression))
	}

	return path, known
}

func checkReviewedFile(t *testing.T, path string, known []string) {
	t.Helper()

	root := t.TempDir()
	writeFixture(t, filepath.Join(root, "go.mod"), "module example.test/leaks-fixture\n")

	file := filepath.Join(root, path)

	err := os.MkdirAll(filepath.Dir(file), 0o700)
	if err != nil {
		t.Fatal(err)
	}

	text := strings.Join(known, "\n") + "\n"
	writeFixture(t, file, text)
	assertPolicyScan(t, root, false)

	fabricated := "credential = \"" + rand.Text() + rand.Text() + "\"\n"
	writeFixture(t, file, text+fabricated)
	assertPolicyScan(t, root, true)
	writeFixture(t, file, known[0]+"; "+fabricated)
	assertPolicyScan(t, root, true)
}

func assertPolicyScan(t *testing.T, root string, wantFinding bool) {
	t.Helper()

	policy, err := filepath.Abs("../../.gitleaks.toml")
	if err != nil {
		t.Fatal(err)
	}

	module, err := filepath.Abs("go.mod")
	if err != nil {
		t.Fatal(err)
	}

	command := exec.CommandContext(t.Context(), "go", "tool", "-modfile="+module, "gitleaks", "dir", ".",
		"--config", policy, "--redact=100", "--no-banner", "--log-level=error", "--report-format=json",
		"--report-path=-", "--ignore-gitleaks-allow", "--gitleaks-ignore-path=/dev/null", "--max-archive-depth=1")
	command.Dir = root

	output, err := command.CombinedOutput()
	if bytes.Contains(output, []byte("ghp_")) {
		t.Fatal("archive scanner emitted an unredacted fabricated token")
	}

	assertFindingState(t, output, err, wantFinding)
}

func assertFindingState(t *testing.T, output []byte, err error, wantFinding bool) {
	t.Helper()

	failure, failed := errors.AsType[*exec.ExitError](err)

	if wantFinding && (!failed || failure.ExitCode() != 1) || !wantFinding && err != nil {
		t.Fatal("real scanner did not honor the constrained policy")
	}

	var findings []struct {
		Secret string `json:"secret"`
	}

	err = json.Unmarshal(output, &findings)
	if err != nil || wantFinding != (len(findings) > 0) {
		t.Fatal("scanner did not return the expected finding state")
	}

	for _, finding := range findings {
		if finding.Secret != "REDACTED" {
			t.Fatal("policy test report contains an unredacted value")
		}
	}
}

func exactLiteral(t *testing.T, expression string) string {
	t.Helper()

	if !strings.HasPrefix(expression, "^") || !strings.HasSuffix(expression, "$") {
		t.Fatal("reviewed expression must be anchored")
	}

	literal := strings.TrimSuffix(strings.TrimPrefix(expression, "^"), "$")
	literal = strings.TrimSuffix(strings.TrimPrefix(literal, `\s*`), `\s*`)

	parsed, err := syntax.Parse(literal, syntax.Perl)
	if err != nil || parsed.Op != syntax.OpLiteral {
		t.Fatal("reviewed expression must contain only an exact literal")
	}

	value := string(parsed.Rune)
	if regexp.QuoteMeta(value) != literal {
		// Explicit Go whitespace escapes are equivalent to literal whitespace.
		canonical := strings.NewReplacer(`\n`, "\n", `\r`, "\r", `\t`, "\t").Replace(literal)
		if regexp.QuoteMeta(value) != canonical {
			t.Fatal("reviewed literal has unsupported regex behavior")
		}
	}

	return value
}
