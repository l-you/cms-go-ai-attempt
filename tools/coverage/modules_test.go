package main

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestSourceModulesRejectsUnexpectedAndLinkedInputs(t *testing.T) {
	t.Parallel()

	const symlink = "symlink"

	for _, scenario := range []string{"unexpected", "private", symlink, "hardlink"} {
		t.Run(scenario, func(t *testing.T) {
			t.Parallel()

			root, _ := reporterFixture(t, coreFixture, 1, 1)
			initializeCoverageGit(t, root)
			path := filepath.Join(root, "tools/helper/go.mod")

			var err error

			switch scenario {
			case "unexpected":
				writeFixture(t, filepath.Join(root, "examples/helper/go.mod"), "not parsed")
			case "private":
				writeFixture(t, filepath.Join(root, "tools/.aws/go.mod"), "not parsed")
			case symlink, "hardlink":
				external := filepath.Join(t.TempDir(), moduleFilename)
				writeFixture(t, external, "owned synthetic input, not parsed")

				err = os.MkdirAll(filepath.Dir(path), 0o700)
				if err != nil {
					t.Fatal(err)
				}

				if scenario == symlink {
					err = os.Symlink(external, path)
				} else {
					err = os.Link(external, path)
				}
			default:
				t.Fatal("unknown fixture scenario")
			}

			if err != nil {
				t.Fatal(err)
			}

			_, err = sourceModules(t.Context(), root)
			if !errors.Is(err, errIncomplete) {
				t.Fatalf("unsafe module inventory passed: %v", err)
			}
		})
	}
}

func TestSourceModulesIgnoreLegacyAndBuildFixtures(t *testing.T) {
	t.Parallel()

	root, _ := reporterFixture(t, coreFixture, 1, 1)
	initializeCoverageGit(t, root)
	writeFixture(t, filepath.Join(root, ".gitignore"), "tools/ignored/\n")

	for _, name := range []string{"cms/go.mod", "coverage/fixture/go.mod", "tools/ignored/go.mod"} {
		writeFixture(t, filepath.Join(root, name), "not parsed")
	}

	writeFixture(t, filepath.Join(root, "tools/helper/go.mod"), "module github.com/RevoTale/cms-go/tools/helper\n")

	modules, err := sourceModules(t.Context(), root)
	if err != nil {
		t.Fatal(err)
	}

	want := []string{root, filepath.Join(root, "tools/helper")}
	if !slices.Equal(modules, want) {
		t.Fatalf("module inventory = %v; want %v", modules, want)
	}
}
