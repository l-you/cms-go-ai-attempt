package sourcesnapshot

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

func openDestination(root *os.Root, repository, destination string) (*os.Root, error) {
	name, err := destinationName(repository, destination)
	if err != nil {
		return nil, err
	}

	parent, err := openCoverage(root)
	if err != nil {
		return nil, err
	}

	err = parent.Mkdir(name, directoryMode)
	if err != nil {
		return nil, fmt.Errorf("reserve fresh snapshot: %w", errors.Join(err, parent.Close()))
	}

	target, err := parent.OpenRoot(name)

	closeErr := parent.Close()
	if err != nil {
		return nil, fmt.Errorf("open snapshot directory: %w", errors.Join(err, closeErr))
	}

	if closeErr != nil {
		return nil, fmt.Errorf("close snapshot parent: %w", errors.Join(closeErr, target.Close()))
	}

	return target, nil
}

func destinationName(repository, destination string) (string, error) {
	workspace, err := filepath.Abs(repository)
	if err != nil {
		return "", fmt.Errorf("resolve source workspace: %w", err)
	}

	absolute, err := filepath.Abs(destination)
	if err != nil {
		return "", fmt.Errorf("resolve snapshot destination: %w", err)
	}

	relative, err := filepath.Rel(workspace, absolute)
	if err != nil || filepath.Dir(relative) != "coverage" {
		return "", errBoundary
	}

	return filepath.Base(relative), nil
}

func openCoverage(root *os.Root) (*os.Root, error) {
	info, err := root.Lstat("coverage")
	if errors.Is(err, os.ErrNotExist) {
		createErr := root.Mkdir("coverage", directoryMode)
		if createErr != nil {
			return nil, fmt.Errorf("create snapshot parent: %w", createErr)
		}

		info, err = root.Lstat("coverage")
	}

	if err != nil {
		return nil, fmt.Errorf("inspect snapshot parent: %w", err)
	}

	if !info.IsDir() {
		return nil, errBoundary
	}

	parent, err := root.OpenRoot("coverage")
	if err != nil {
		return nil, fmt.Errorf("open snapshot parent: %w", err)
	}

	actual, err := parent.Stat(".")
	if err != nil || !os.SameFile(info, actual) {
		return nil, errors.Join(errBoundary, err, parent.Close())
	}

	return parent, nil
}
