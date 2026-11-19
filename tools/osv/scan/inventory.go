// Package scan discovers project lockfiles and invokes the pinned OSV scanner.
package scan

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

// ErrInventory means scanner input is missing, unexpected or outside the source boundary.
var ErrInventory = errors.New("invalid dependency manifest inventory")

// Inventory lists current tracked/nonignored manifests without recursively reading the workspace.
func Inventory(ctx context.Context, repository string) ([]string, error) {
	base, err := filepath.Abs(repository)
	if err != nil {
		return nil, fmt.Errorf("resolve project root: %w", err)
	}

	command := exec.CommandContext(ctx, "git", "ls-files", "--cached", "--others", "--exclude-standard", "-z",
		"--", moduleFilename, "pnpm-lock.yaml", ":(glob)**/go.mod", ":(top,exclude,literal)cms",
		":(top,exclude,literal)coverage")
	command.Dir = base

	output, err := command.Output()
	if err != nil {
		return nil, fmt.Errorf("enumerate project manifests: %w", err)
	}

	root, err := os.OpenRoot(base)
	if err != nil {
		return nil, fmt.Errorf("open project root: %w", err)
	}

	paths, inventoryErr := inspectPaths(root, base, output)

	return paths, errors.Join(inventoryErr, root.Close())
}

func inspectPaths(root *os.Root, base string, output []byte) ([]string, error) {
	seen := make(map[string]bool)
	paths := make([]string, 0)

	for name := range strings.SplitSeq(string(output), "\x00") {
		if name == "" || seen[name] {
			continue
		}

		if !allowedManifest(name) {
			return nil, ErrInventory
		}

		err := inspectFile(root, name)
		if err != nil {
			return nil, err
		}

		seen[name] = true

		paths = append(paths, filepath.Join(base, name))
	}

	for _, required := range []string{moduleFilename, "pnpm-lock.yaml", "tools/go.mod", "tools/osv/go.mod"} {
		if !seen[required] {
			return nil, fmt.Errorf("%w: required manifest absent", ErrInventory)
		}
	}

	slices.Sort(paths)

	return paths, nil
}

func allowedManifest(name string) bool {
	if !fs.ValidPath(name) {
		return false
	}

	for part := range strings.SplitSeq(name, "/") {
		if strings.HasPrefix(part, ".") {
			return false
		}
	}

	return name == moduleFilename || name == "pnpm-lock.yaml" ||
		strings.HasPrefix(name, "tools/") && filepath.Base(name) == moduleFilename
}

func inspectFile(root *os.Root, name string) error {
	parts := strings.Split(name, "/")

	for index := range parts {
		info, err := root.Lstat(strings.Join(parts[:index+1], "/"))
		if err != nil {
			return fmt.Errorf("inspect manifest path: %w", err)
		}

		if info.Mode()&os.ModeSymlink != 0 || index < len(parts)-1 && !info.IsDir() {
			return ErrInventory
		}

		if index == len(parts)-1 {
			stat, valid := info.Sys().(*syscall.Stat_t)
			if !info.Mode().IsRegular() || !valid || stat.Nlink != 1 {
				return ErrInventory
			}
		}
	}

	return nil
}
