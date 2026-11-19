package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
)

const moduleFilename = "go.mod"

// sourceModules discovers owned root/tool modules without recursively reading ignored state.
func sourceModules(ctx context.Context, root string) ([]string, error) {
	command := exec.CommandContext(ctx, "git", "ls-files", "--cached", "--others", "--exclude-standard", "-z",
		"--", moduleFilename, ":(glob)**/go.mod", ":(glob)**/*.go",
		":(top,exclude,literal)cms", ":(top,exclude,literal)coverage")
	command.Dir = root

	output, err := command.Output()
	if err != nil {
		return nil, fmt.Errorf("list coverage modules: %w", err)
	}

	files, err := os.OpenRoot(root)
	if err != nil {
		return nil, fmt.Errorf("open coverage repository: %w", err)
	}

	modules, inspectErr := inspectModules(files, root, output)

	return modules, errors.Join(inspectErr, files.Close())
}

func inspectModules(files *os.Root, root string, output []byte) ([]string, error) {
	seen := make(map[string]bool)
	modules := make([]string, 0)

	for name := range strings.SplitSeq(string(output), "\x00") {
		if name == "" || seen[name] {
			continue
		}

		if strings.HasSuffix(name, ".go") {
			err := inspectSourceFile(files, name)
			if err != nil {
				return nil, err
			}

			continue
		}

		if !modulePath(name) {
			return nil, fmt.Errorf("%w: unexpected module location", errIncomplete)
		}

		err := inspectSourceFile(files, name)
		if err != nil {
			return nil, err
		}

		seen[name] = true

		modules = append(modules, filepath.Join(root, filepath.Dir(name)))
	}

	if !seen[moduleFilename] {
		return nil, fmt.Errorf("%w: root module missing", errIncomplete)
	}

	slices.Sort(modules)

	return modules, nil
}

func modulePath(name string) bool {
	if !fs.ValidPath(name) || filepath.Base(name) != moduleFilename {
		return false
	}

	for part := range strings.SplitSeq(name, "/") {
		if strings.HasPrefix(part, ".") {
			return false
		}
	}

	return name == moduleFilename || strings.HasPrefix(name, "tools/")
}

func inspectSourceFile(files *os.Root, name string) error {
	parts := strings.Split(name, "/")

	for index := range parts {
		info, err := files.Lstat(strings.Join(parts[:index+1], "/"))
		if err != nil {
			return fmt.Errorf("inspect coverage source: %w", err)
		}

		if info.Mode()&os.ModeSymlink != 0 || index < len(parts)-1 && !info.IsDir() {
			return fmt.Errorf("%w: linked source path", errIncomplete)
		}

		if index == len(parts)-1 {
			stat, valid := info.Sys().(*syscall.Stat_t)
			if !info.Mode().IsRegular() || !valid || stat.Nlink != 1 {
				return fmt.Errorf("%w: nonregular or multiply linked source", errIncomplete)
			}
		}
	}

	return nil
}
