// Package quality checks repository source contracts outside the CMS runtime.
package quality

import "strings"

// ForbiddenCoreImports returns dependencies outside the standard library and core.
func ForbiddenCoreImports(imports []string, standardLibrary map[string]bool) []string {
	const corePrefix = "github.com/RevoTale/cms-go/internal/core/"

	forbidden := make([]string, 0, len(imports))

	for _, imported := range imports {
		if standardLibrary[imported] || strings.HasPrefix(imported, corePrefix) {
			continue
		}

		forbidden = append(forbidden, imported)
	}

	return forbidden
}
