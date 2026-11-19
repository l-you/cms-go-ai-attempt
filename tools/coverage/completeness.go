package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/tools/cover"
)

const cmsModulePrefix = "github.com/RevoTale/cms-go/"

var errIncomplete = errors.New("incomplete coverage input")

// checkComplete verifies every owned module compiled source set, never a hand-selected allowlist.
func checkComplete(profile, source string) error {
	present, err := profileFiles(profile)
	if err != nil {
		return err
	}

	ctx, stop := context.WithTimeout(context.Background(), time.Minute)
	defer stop()

	root, err := filepath.Abs(source)
	if err != nil {
		return fmt.Errorf("resolve coverage source: %w", err)
	}

	modules, err := sourceModules(ctx, root)
	if err != nil {
		return err
	}

	sources := 0

	for _, directory := range modules {
		command := exec.CommandContext(ctx, "go", "list", "-json",
			"-tags=integration,s3integration,securityintegration", "./...")
		command.Dir = directory

		output, listErr := command.Output()
		if listErr != nil {
			return fmt.Errorf("list compiled coverage sources: %w", listErr)
		}

		count, validateErr := validatePackages(root, output, present)
		if validateErr != nil {
			return validateErr
		}

		sources += count
	}

	if sources == 0 {
		return fmt.Errorf("%w: empty compiled source set", errIncomplete)
	}

	return nil
}

func profileFiles(profiles string) (map[string]bool, error) {
	present := make(map[string]bool)

	for name := range strings.SplitSeq(profiles, ",") {
		profile, err := cover.ParseProfiles(name)
		if err != nil {
			return nil, fmt.Errorf("parse coverage profile: %w", err)
		}

		for _, file := range profile {
			if file.Mode != "atomic" || !strings.HasPrefix(file.FileName, cmsModulePrefix) {
				return nil, fmt.Errorf("%w: expected atomic CMS profile", errIncomplete)
			}

			present[strings.TrimPrefix(file.FileName, cmsModulePrefix)] = true
		}
	}

	return present, nil
}

func validatePackages(root string, output []byte, present map[string]bool) (int, error) {
	decoder := json.NewDecoder(bytes.NewReader(output))
	sources := 0

	for {
		var compiled struct {
			Dir      string   `json:"dir"`
			GoFiles  []string `json:"goFiles"`
			CgoFiles []string `json:"cgoFiles"`
		}

		err := decoder.Decode(&compiled)
		if errors.Is(err, io.EOF) {
			return sources, nil
		}

		if err != nil {
			return 0, fmt.Errorf("decode native source set: %w", err)
		}

		for _, filename := range append(compiled.GoFiles, compiled.CgoFiles...) {
			path, relativeErr := filepath.Rel(root, filepath.Join(compiled.Dir, filename))
			if relativeErr != nil || !fs.ValidPath(filepath.ToSlash(path)) {
				return 0, fmt.Errorf("%w: source outside module", errIncomplete)
			}

			if generatedPath(path) {
				continue
			}

			sources++

			err = validateSource(os.DirFS(root), path, present[path])
			if err != nil {
				return 0, err
			}
		}
	}
}

func generatedPath(path string) bool {
	return strings.HasPrefix(path, "internal/adapters/postgres/sqlgen/") ||
		strings.HasPrefix(path, "internal/transport/graphql/generated/") ||
		strings.HasPrefix(path, "internal/transport/graphql/model/")
}

func validateSource(files fs.FS, path string, present bool) error {
	body, err := fs.ReadFile(files, path)
	if err != nil {
		return fmt.Errorf("read coverage source: %w", err)
	}

	parsed, err := parser.ParseFile(token.NewFileSet(), path, body, parser.ParseComments)
	if err != nil {
		return fmt.Errorf("parse coverage source: %w", err)
	}

	for _, group := range parsed.Comments {
		for _, comment := range group.List {
			if strings.Contains(comment.Text, "coverage-ignore") {
				return fmt.Errorf("%w: forbidden annotation in %s", errIncomplete, path)
			}
		}
	}

	executable := false

	ast.Inspect(parsed, func(node ast.Node) bool {
		block, ok := node.(*ast.BlockStmt)
		if ok && len(block.List) > 0 {
			executable = true
		}

		return true
	})

	if executable && !present {
		return fmt.Errorf("%w: handwritten source omitted: %s", errIncomplete, path)
	}

	return nil
}
