package quality

import (
	"fmt"
	"io/fs"
	"strings"
)

// CheckRepository scans handwritten Go files, excluding legacy and generated dependency trees.
func CheckRepository(repository fs.FS) ([]Finding, error) {
	findings := make([]Finding, 0)

	walkErr := fs.WalkDir(repository, ".", func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return fmt.Errorf("walk %s: %w", path, walkErr)
		}

		if entry.IsDir() {
			return directoryAction(path)
		}

		if !strings.HasSuffix(path, ".go") {
			return nil
		}

		source, err := fs.ReadFile(repository, path)
		if err != nil {
			return fmt.Errorf("read %s: %w", path, err)
		}

		issues, err := CheckGoLimits(path, source)
		if err != nil {
			return err
		}

		findings = append(findings, issues...)

		return nil
	})
	if walkErr != nil {
		return nil, fmt.Errorf("check repository source limits: %w", walkErr)
	}

	return findings, nil
}

func directoryAction(path string) error {
	switch path {
	case ".git", ".pnpm-store", "cms", "vendor", "node_modules", "admin/node_modules":
		return fs.SkipDir
	case "admin/.next", "admin/out", "bin", "coverage":
		return fs.SkipDir
	default:
		return nil
	}
}
