// Package processcoverage selects explicitly instrumented binaries for native tests.
package processcoverage

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const directoryMode = 0o700

var errConfiguration = errors.New("invalid native coverage configuration")

// Configure changes only CMS API/worker commands when an absolute counter root is supplied.
// Call after setting the command environment. Empty counters preserve the ordinary fixture.
func Configure(command *exec.Cmd, workspace, counters string) error {
	if counters == "" {
		return nil
	}

	name := filepath.Base(command.Path)
	if !filepath.IsAbs(counters) || (name != "cms-api" && name != "cms-worker") {
		return errConfiguration
	}

	root, err := filepath.Abs(workspace)
	if err != nil {
		return fmt.Errorf("resolve coverage workspace: %w", err)
	}

	directory := filepath.Join(counters, name)

	err = os.MkdirAll(directory, directoryMode)
	if err != nil {
		return fmt.Errorf("create process coverage directory: %w", err)
	}

	command.Path = filepath.Join(root, "coverage", "bin", name)
	command.Args[0] = command.Path

	environment := make([]string, 0, len(command.Env)+1)

	for _, variable := range command.Env {
		if !strings.HasPrefix(variable, "GOCOVERDIR=") {
			environment = append(environment, variable)
		}
	}

	environment = append(environment, "GOCOVERDIR="+directory)
	command.Env = environment

	return nil
}
