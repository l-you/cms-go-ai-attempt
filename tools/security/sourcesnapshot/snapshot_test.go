package sourcesnapshot_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/RevoTale/cms-go/tools/security/sourcesnapshot"
)

type gitOperation uint8

const (
	initRepository gitOperation = iota + 1
	addFiles
	showIndex
)

func TestCreateCopiesOnlyCandidateSourceAndPreservesTheIndex(t *testing.T) {
	t.Parallel()

	root := repository(t)
	writeFile(t, filepath.Join(root, ".gitignore"), "ignored/\n")
	writeFile(t, filepath.Join(root, "source.go"), "package initial\n")
	git(t, root, addFiles)
	writeFile(t, filepath.Join(root, "source.go"), "package current\n")
	writeFile(t, filepath.Join(root, "new.txt"), "new source")
	writeFile(t, filepath.Join(root, "ignored", "not-source"), "not exported")
	writeFile(t, filepath.Join(root, "cms", "legacy"), "not exported")
	destination := filepath.Join(root, "coverage", "snapshot")
	count, err := sourcesnapshot.Create(t.Context(), root, destination)

	if err != nil || count != 3 {
		t.Fatalf("source export count=%d error=%v", count, err)
	}

	exported, err := os.OpenRoot(destination)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		closeErr := exported.Close()
		if closeErr != nil {
			t.Error(closeErr)
		}
	})

	body, err := exported.ReadFile("source.go")
	if err != nil || string(body) != "package current\n" {
		t.Fatal("snapshot does not contain current working-tree bytes")
	}

	if git(t, root, showIndex) != "package initial\n" {
		t.Fatal("source export changed the index")
	}
}

func TestCreateRejectsSymlinksRuntimeAuthStateAndExistingDestination(t *testing.T) {
	t.Parallel()

	for _, name := range []string{"link", ".aws/credentials", ".env", ".npmrc", ".netrc", ".docker/config.json"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			root := repository(t)
			if name == "link" {
				err := os.Symlink(filepath.Join(t.TempDir(), "external"), filepath.Join(root, name))
				if err != nil {
					t.Fatal(err)
				}
			} else {
				writeFile(t, filepath.Join(root, name), "not inspected")
			}

			_, err := sourcesnapshot.Create(t.Context(), root, filepath.Join(root, "coverage", "snapshot"))
			if err == nil {
				t.Fatal("source boundary was not enforced")
			}
		})
	}

	root := repository(t)
	writeFile(t, filepath.Join(root, "source.go"), "package source\n")
	destination := filepath.Join(root, "coverage", "existing")

	err := os.MkdirAll(destination, 0o700)
	if err != nil {
		t.Fatal(err)
	}

	_, err = sourcesnapshot.Create(t.Context(), root, destination)
	if err == nil {
		t.Fatal("existing destination accepted")
	}
}

func repository(t *testing.T) string {
	t.Helper()

	root := t.TempDir()
	git(t, root, initRepository)

	return root
}

func git(t *testing.T, root string, operation gitOperation) string {
	t.Helper()

	var command *exec.Cmd

	switch operation {
	case initRepository:
		command = exec.CommandContext(t.Context(), "git", "init", "--quiet")
	case addFiles:
		command = exec.CommandContext(t.Context(), "git", "add", ".")
	case showIndex:
		command = exec.CommandContext(t.Context(), "git", "show", ":source.go")
	default:
		t.Fatal("invalid fixture operation")
	}

	command.Dir = root

	body, err := command.CombinedOutput()
	if err != nil {
		t.Fatal("owned Git fixture failed")
	}

	return string(body)
}

func writeFile(t *testing.T, path, body string) {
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

func TestCreateRejectsLinkedFilesAndEscapingOutput(t *testing.T) {
	t.Parallel()

	t.Run("external hard link", func(t *testing.T) {
		t.Parallel()

		root := repository(t)
		external := filepath.Join(t.TempDir(), "synthetic")
		writeFile(t, external, "must not be read")

		err := os.Link(external, filepath.Join(root, "linked"))
		if err != nil {
			t.Fatal(err)
		}

		destination := filepath.Join(root, "coverage", "snapshot")

		err = os.MkdirAll(filepath.Dir(destination), 0o700)
		if err != nil {
			t.Fatal(err)
		}

		_, err = sourcesnapshot.Create(t.Context(), root, destination)
		if err == nil {
			t.Fatal("multiply-linked candidate was read")
		}
	})

	t.Run("symlinked coverage", func(t *testing.T) {
		t.Parallel()

		root := repository(t)
		writeFile(t, filepath.Join(root, "source.go"), "package source\n")
		external := t.TempDir()

		err := os.Symlink(external, filepath.Join(root, "coverage"))
		if err != nil {
			t.Fatal(err)
		}

		_, err = sourcesnapshot.Create(t.Context(), root, filepath.Join(root, "coverage", "snapshot"))
		if err == nil {
			t.Fatal("snapshot escaped through its destination parent")
		}

		entries, readErr := os.ReadDir(external)
		if readErr != nil || len(entries) != 0 {
			t.Fatal("export created output outside the owned source root")
		}
	})
}
