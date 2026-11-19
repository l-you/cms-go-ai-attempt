// Package sourcesnapshot exports only current Git-candidate source for offline scanning.
package sourcesnapshot

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
)

const (
	directoryMode = 0o700
	fileMode      = 0o600
)

var errBoundary = errors.New("source snapshot boundary violation")

// Create exports existing tracked/nonignored untracked files without changing the Git index.
// It rejects symlinks/authentication state and excludes the read-only legacy gitlink.
func Create(ctx context.Context, repository, destination string) (int, error) {
	command := exec.CommandContext(ctx, "git", "ls-files", "--cached", "--others", "--exclude-standard",
		"-z", "--", ".", ":(top,exclude,literal)cms", ":(top,exclude,literal)coverage")
	command.Dir = repository

	output, err := command.Output()
	if err != nil {
		return 0, fmt.Errorf("list candidate source: %w", err)
	}

	source, err := os.OpenRoot(repository)
	if err != nil {
		return 0, fmt.Errorf("open source root: %w", err)
	}

	target, err := openDestination(source, repository, destination)
	if err != nil {
		return 0, fmt.Errorf("open snapshot root: %w", errors.Join(err, source.Close()))
	}

	count, copyErr := copySources(ctx, source, target, output)

	return count, errors.Join(copyErr, target.Close(), source.Close())
}

func copySources(ctx context.Context, source, target *os.Root, output []byte) (int, error) {
	seen := make(map[string]bool)
	count := 0

	for path := range strings.SplitSeq(string(output), "\x00") {
		if path == "" || seen[path] {
			continue
		}

		seen[path] = true

		err := ctx.Err()
		if err != nil {
			return count, fmt.Errorf("source export canceled: %w", err)
		}

		copied, copyErr := copyCandidate(source, target, path)
		if copyErr != nil {
			return count, copyErr
		}

		if copied {
			count++
		}
	}

	if count == 0 {
		return 0, errBoundary
	}

	return count, nil
}

func copyCandidate(source, target *os.Root, path string) (bool, error) {
	if !fs.ValidPath(path) || authenticationState(path) {
		return false, errBoundary
	}

	info, err := sourceInfo(source, path)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}

	if err != nil {
		return false, fmt.Errorf("inspect candidate source: %w", err)
	}

	input, err := source.Open(path)
	if err != nil {
		return false, fmt.Errorf("read candidate source: %w", err)
	}

	actual, err := input.Stat()
	if err != nil || !singleLink(actual) || !os.SameFile(info, actual) {
		return false, errors.Join(errBoundary, input.Close())
	}

	copyErr := writeCandidate(target, path, input)
	copyErr = errors.Join(copyErr, input.Close())

	return copyErr == nil, copyErr
}

func writeCandidate(target *os.Root, path string, input io.Reader) error {
	err := target.MkdirAll(filepath.Dir(path), directoryMode)
	if err != nil {
		return fmt.Errorf("create snapshot parent: %w", err)
	}

	output, err := target.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, fileMode)
	if err != nil {
		return fmt.Errorf("write source snapshot: %w", err)
	}

	_, copyErr := io.Copy(output, input)

	closeErr := output.Close()
	if copyErr != nil || closeErr != nil {
		return fmt.Errorf("copy candidate source: %w", errors.Join(copyErr, closeErr))
	}

	return nil
}

func sourceInfo(root *os.Root, path string) (fs.FileInfo, error) {
	parts := strings.Split(path, "/")

	var info fs.FileInfo

	for index := range parts {
		current, err := root.Lstat(strings.Join(parts[:index+1], "/"))
		if err != nil {
			return nil, fmt.Errorf("inspect source path: %w", err)
		}

		if current.Mode()&os.ModeSymlink != 0 || index < len(parts)-1 && !current.IsDir() {
			return nil, errBoundary
		}

		info = current
	}

	if info == nil || !info.Mode().IsRegular() || !singleLink(info) {
		return nil, errBoundary
	}

	return info, nil
}

func authenticationState(path string) bool {
	for component := range strings.SplitSeq(path, "/") {
		if privateAuthenticationComponent(component) {
			return true
		}

		if component == ".env" || strings.HasPrefix(component, ".env.") &&
			component != ".env.example" && component != ".env.sample" && component != ".env.template" {
			return true
		}
	}

	return false
}

func singleLink(info fs.FileInfo) bool {
	if info == nil {
		return false
	}

	stat, ok := info.Sys().(*syscall.Stat_t)

	return ok && stat.Nlink == 1
}

func privateAuthenticationComponent(component string) bool {
	switch component {
	case ".aws", ".ssh", ".git", ".docker", ".kube", ".azure", ".netrc", "_netrc",
		".npmrc", ".pypirc", ".git-credentials":
		return true
	default:
		return false
	}
}
