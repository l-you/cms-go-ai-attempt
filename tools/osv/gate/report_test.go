package gate_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/RevoTale/cms-go/tools/osv/gate"
)

const sourcePath = "/source/go.mod"

func TestAssessDistinguishesCleanLowerHighAndUnknownSeverity(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name  string
		score string
		code  int
		want  error
	}{
		{name: "clean", score: "none", code: 0, want: nil},
		{name: "lower", score: "6.9", code: 1, want: nil},
		{name: "high boundary", score: "7.0", code: 1, want: gate.ErrHighRisk},
		{name: "critical", score: "10.0", code: 1, want: gate.ErrHighRisk},
		{name: "unknown", score: "", code: 1, want: gate.ErrUnresolved},
		{name: "invalid", score: "invalid", code: 1, want: gate.ErrUnresolved},
		{name: "not finite", score: "NaN", code: 1, want: gate.ErrUnresolved},
		{name: "infinite", score: "+Inf", code: 1, want: gate.ErrUnresolved},
		{name: "too high", score: "10.1", code: 1, want: gate.ErrUnresolved},
		{name: "negative", score: "-1", code: 1, want: gate.ErrUnresolved},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			summary, err := gate.Assess(strings.NewReader(report(testCase.score)), testCase.code, []string{sourcePath})
			if !errors.Is(err, testCase.want) || summary.Sources != 1 || summary.Packages != 1 {
				t.Fatalf("assessment=%+v error=%v", summary, err)
			}
		})
	}
}

func TestAssessRejectsToolErrorsEmptyAndContradictoryReports(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		body string
		code int
		want error
	}{
		{name: "tool failure", body: report("none"), code: 127, want: gate.ErrScanner},
		{name: "no packages exit", body: "{}", code: 128, want: gate.ErrScanner},
		{name: "network failure", body: "", code: 129, want: gate.ErrScanner},
		{name: "invalid JSON", body: "broken", code: 0, want: gate.ErrReport},
		{name: "null JSON", body: "null", code: 0, want: gate.ErrReport},
		{name: "missing sources", body: "{}", code: 0, want: gate.ErrReport},
		{name: "empty sources", body: `{"results":[]}`, code: 0, want: gate.ErrReport},
		{name: "trailing JSON", body: report("none") + "{}", code: 0, want: gate.ErrReport},
		{name: "success with findings", body: report("7.5"), code: 0, want: gate.ErrReport},
		{name: "findings without groups", body: report("none"), code: 1, want: gate.ErrReport},
		{name: "empty packages", body: `{"results":[{"source":{"path":"/source/go.mod","type":"lockfile"},"packages":[]}]}`,
			code: 0, want: gate.ErrReport},
		{name: "unmatched finding", body: strings.ReplaceAll(report("7.5"), `"ids":["ADVISORY-1"]`, `"ids":["ADVISORY-2"]`),
			code: 1, want: gate.ErrReport},
		{name: "conflicting severity", body: strings.ReplaceAll(report("9.8"),
			`"max_severity":"9.8"`, `"max_severity":"9.8","max_severity":"6.9"`),
			code: 1, want: gate.ErrReport},
		{name: "case-folded severity", body: strings.ReplaceAll(report("9.8"),
			`"max_severity":"9.8"`, `"max_severity":"9.8","MAX_SEVERITY":"6.9"`),
			code: 1, want: gate.ErrReport},
		{name: "unicode-folded severity", body: strings.ReplaceAll(report("9.8"),
			`"max_severity":"9.8"`, `"max_severity":"9.8","max_ſeverity":"6.9"`),
			code: 1, want: gate.ErrReport},
		{name: "empty finding ID", body: strings.ReplaceAll(report("7.5"), "ADVISORY-1", ""),
			code: 1, want: gate.ErrReport},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			_, err := gate.Assess(strings.NewReader(testCase.body), testCase.code, []string{sourcePath})
			if !errors.Is(err, testCase.want) {
				t.Fatalf("expected %v, got %v", testCase.want, err)
			}
		})
	}
}

func TestAssessRequiresEveryExpectedSourceExactlyOnce(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		body string
		want []string
	}{
		{name: "missing source", body: report("none"), want: []string{sourcePath, "/source/pnpm-lock.yaml"}},
		{name: "unexpected source", body: report("none"), want: []string{"/other/go.mod"}},
		{name: "empty expectation", body: report("none"), want: nil},
		{name: "duplicate expectation", body: report("none"), want: []string{sourcePath, sourcePath}},
		{name: "nonlockfile", body: strings.ReplaceAll(report("none"), "lockfile", "sbom"), want: []string{sourcePath}},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			_, err := gate.Assess(strings.NewReader(testCase.body), 0, testCase.want)
			if !errors.Is(err, gate.ErrReport) {
				t.Fatalf("incomplete inventory accepted: %v", err)
			}
		})
	}
}

func report(score string) string {
	findings := ""
	if score != "none" {
		findings = `,"vulnerabilities":[{"id":"ADVISORY-1"}],"groups":[{"ids":["ADVISORY-1"],"max_severity":"` + score + `"}]`
	}

	return `{"results":[{"source":{"path":"/source/go.mod","type":"lockfile"},` +
		`"packages":[{"package":{"name":"example.test/dependency","version":"1.0.0","ecosystem":"Go"}` + findings + `}]}]}`
}
