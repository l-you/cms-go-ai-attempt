package main

import (
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestCompleteCoverageRejectsMissingNestedModule(t *testing.T) {
	t.Parallel()

	root, profile := reporterFixture(t, coreFixture, 1, 1)
	initializeCoverageGit(t, root)
	writeFixture(t, filepath.Join(root, "tools/helper/go.mod"), "module github.com/RevoTale/cms-go/tools/helper\n")
	writeFixture(t, filepath.Join(root, "tools/helper/value.go"), "package helper\nfunc value() int { return 1 }\n")

	err := checkComplete(profile, root)
	if !errors.Is(err, errIncomplete) || !strings.Contains(err.Error(), "tools/helper/value.go") {
		t.Fatalf("missing nested handwritten source was not rejected: %v", err)
	}
}

func TestCompleteCoverageCountsZeroHitNestedModule(t *testing.T) {
	t.Parallel()

	root, profile := reporterFixture(t, coreFixture, 1, 1)
	initializeCoverageGit(t, root)
	writeFixture(t, filepath.Join(root, "tools/helper/go.mod"), "module github.com/RevoTale/cms-go/tools/helper\n")
	writeFixture(t, filepath.Join(root, "tools/helper/value.go"), "package helper\nfunc value() int { return 1 }\n")

	combined := "mode: atomic\n" +
		"github.com/RevoTale/cms-go/internal/core/content/example.go:2.18,4.2 1 1\n" +
		"github.com/RevoTale/cms-go/tools/helper/value.go:2.18,2.28 1 0\n"
	writeFixture(t, profile, combined)

	err := checkComplete(profile, root)
	if err != nil {
		t.Fatal(err)
	}

	err = checkCoverage(profile, root, "go", io.Discard)
	if !errors.Is(err, errThreshold) || !strings.Contains(err.Error(), "1/2 statements") {
		t.Fatalf("zero-hit nested statements were not included in the aggregate: %v", err)
	}
}

func initializeCoverageGit(t *testing.T, root string) {
	t.Helper()

	command := exec.CommandContext(t.Context(), "git", "init", "--quiet")
	command.Dir = root

	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("initialize owned coverage fixture: %v %s", err, output)
	}
}

func TestCompleteCoverageAllowsModulesWithoutExecutableSource(t *testing.T) {
	t.Parallel()

	for _, body := range []string{"", "package helper\ntype ID uint16\n"} {
		t.Run(body, func(t *testing.T) {
			t.Parallel()

			root, profile := reporterFixture(t, coreFixture, 1, 1)
			initializeCoverageGit(t, root)
			writeFixture(t, filepath.Join(root, "tools/pins/go.mod"), "module github.com/RevoTale/cms-go/tools/pins\n")

			if body != "" {
				writeFixture(t, filepath.Join(root, "tools/pins/value.go"), body)
			}

			err := checkComplete(profile, root)
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestCompleteCoverageRejectsEntirelyEmptyRepository(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	initializeCoverageGit(t, root)
	writeFixture(t, filepath.Join(root, moduleFilename), "module github.com/RevoTale/cms-go\n")

	profile := filepath.Join(root, "empty.out")
	writeFixture(t, profile, "mode: atomic\n")

	err := checkComplete(profile, root)
	if !errors.Is(err, errIncomplete) {
		t.Fatalf("entirely empty repository passed: %v", err)
	}
}

func TestCompleteCoverageRejectsMissingTrackedNestedSource(t *testing.T) {
	t.Parallel()

	root, profile := reporterFixture(t, coreFixture, 1, 1)
	initializeCoverageGit(t, root)
	writeFixture(t, filepath.Join(root, "tools/helper/go.mod"), "module github.com/RevoTale/cms-go/tools/helper\n")
	path := filepath.Join(root, "tools/helper/value.go")
	writeFixture(t, path, "package helper\nfunc value() int { return 1 }\n")

	command := exec.CommandContext(t.Context(), "git", "add", "tools/helper")
	command.Dir = root

	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("track owned fixture: %v %s", err, output)
	}

	err = os.Remove(path)
	if err != nil {
		t.Fatal(err)
	}

	err = checkComplete(profile, root)
	if err == nil {
		t.Fatal("missing tracked source was accepted as an empty tool module")
	}
}
