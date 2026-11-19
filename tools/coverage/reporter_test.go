package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	coreScope   = "core"
	coreFixture = "internal/core/content"
)

func TestPinnedReporterBoundaries(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name    string
		scope   string
		path    string
		covered int
		total   int
		pass    bool
	}{
		{"core exact", coreScope, coreFixture, 9000, 10000, true},
		{"core rounded", coreScope, coreFixture, 8995, 10000, false},
		{"go exact", "go", "internal/adapters/postgres", 8000, 10000, true},
		{"go rounded", "go", "internal/adapters/postgres", 7995, 10000, false},
		{"empty", "go", coreFixture, 0, 0, false},
		{"generated sql", "go", "internal/adapters/postgres/sqlgen", 1, 1, false},
		{"generated graphql", "go", "internal/transport/graphql/generated", 1, 1, false},
		{"generated model", "go", "internal/transport/graphql/model", 1, 1, false},
		{"handwritten transport", "go", "internal/transport/graphql", 0, 1, false},
		{"handwritten command", "go", "cmd/cms-api", 0, 1, false},
		{"no core", coreScope, "internal/application", 1, 1, false},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			root, profile := reporterFixture(t, test.path, test.covered, test.total)

			err := checkCoverage(profile, root, test.scope, io.Discard)

			if test.total == 1 && test.covered == 0 && (err == nil || !strings.Contains(err.Error(), "0/1 statements")) {
				t.Fatalf("handwritten statement omitted: %v", err)
			}

			if (err == nil) != test.pass {
				t.Fatalf("checkCoverage error = %v; want pass %t", err, test.pass)
			}
		})
	}
}

func reporterFixture(t *testing.T, path string, covered, total int) (string, string) {
	t.Helper()

	root := t.TempDir()
	writeFixture(t, filepath.Join(root, "go.mod"), "module github.com/RevoTale/cms-go\n\ngo 1.27.4\n")

	filename := path + "/example.go"
	source := "package fixture\nfunc value() int {\n return 1\n}\nfunc other() int {\n return 2\n}\n"
	writeFixture(t, filepath.Join(root, filename), source)

	profile := "mode: atomic\n"
	if total > 0 {
		profile += fmt.Sprintf("github.com/RevoTale/cms-go/%s:2.18,4.2 %d 1\n", filename, covered)
		profile += fmt.Sprintf("github.com/RevoTale/cms-go/%s:5.18,7.2 %d 0\n", filename, total-covered)
	}

	name := filepath.Join(root, "cover.out")
	writeFixture(t, name, profile)

	return root, name
}

func writeFixture(t *testing.T, path, body string) {
	t.Helper()

	err := os.MkdirAll(filepath.Dir(path), 0o700)
	if err != nil {
		t.Fatal(err)
	}

	err = os.WriteFile(path, []byte(body), 0o600)
	if err != nil {
		t.Fatal(err)
	}
}

func TestPinnedReporterMissingProfile(t *testing.T) {
	t.Parallel()

	root, profile := reporterFixture(t, coreFixture, 1, 1)

	err := os.Remove(profile)
	if err != nil {
		t.Fatal(err)
	}

	err = checkCoverage(profile, root, "go", io.Discard)
	if err == nil {
		t.Fatal("missing profile passed")
	}
}
