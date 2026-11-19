package scan_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"

	"github.com/RevoTale/cms-go/tools/osv/scan"
)

const (
	moduleFilename = "go.mod"
	toolsModule    = "tools/go.mod"
	scannerModule  = "tools/osv/go.mod"
	pnpmLock       = "pnpm-lock.yaml"
)

func TestInventoryFindsCurrentManifestsWithoutLegacyOrIgnoredFiles(t *testing.T) {
	t.Parallel()

	root := repository(t)
	for _, name := range []string{moduleFilename, pnpmLock, toolsModule, scannerModule, "tools/new/go.mod"} {
		writeFile(t, root, name, "owned fixture\n")
	}

	writeFile(t, root, ".gitignore", "ignored/\n")
	writeFile(t, root, "ignored/go.mod", "not inspected")
	writeFile(t, root, "cms/go.mod", "legacy read-only evidence")

	actual, err := scan.Inventory(t.Context(), root)
	if err != nil {
		t.Fatal(err)
	}

	expected := []string{moduleFilename, pnpmLock, toolsModule, "tools/new/go.mod", scannerModule}
	for index := range expected {
		expected[index] = filepath.Join(root, expected[index])
	}

	if !slices.Equal(actual, expected) {
		t.Fatal("current manifest inventory is incomplete or includes excluded source")
	}
}

func TestInventoryRejectsMissingRequiredFilesAndLinkedInput(t *testing.T) {
	t.Parallel()

	for _, scenario := range []string{"missing", "symlink", "hardlink"} {
		t.Run(scenario, func(t *testing.T) {
			t.Parallel()

			root := repository(t)
			for _, name := range []string{moduleFilename, toolsModule, scannerModule} {
				writeFile(t, root, name, "owned fixture\n")
			}

			if scenario != "missing" {
				external := filepath.Join(t.TempDir(), "owned-synthetic")
				writeFile(t, filepath.Dir(external), filepath.Base(external), "not inspected")

				var err error

				if scenario == "symlink" {
					err = os.Symlink(external, filepath.Join(root, pnpmLock))
				} else {
					err = os.Link(external, filepath.Join(root, pnpmLock))
				}

				if err != nil {
					t.Fatal(err)
				}
			}

			_, err := scan.Inventory(t.Context(), root)
			if err == nil {
				t.Fatal("incomplete or linked manifest inventory was accepted")
			}
		})
	}
}

func repository(t *testing.T) string {
	t.Helper()

	root := t.TempDir()
	command := exec.CommandContext(t.Context(), "git", "init", "--quiet")
	command.Dir = root

	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("initialize owned Git fixture: %v %s", err, output)
	}

	return root
}

func writeFile(t *testing.T, root, name, body string) {
	t.Helper()

	path := filepath.Join(root, name)

	err := os.MkdirAll(filepath.Dir(path), 0o700)
	if err != nil {
		t.Fatal(err)
	}

	err = os.WriteFile(path, []byte(body), 0o600)
	if err != nil {
		t.Fatal(err)
	}
}
