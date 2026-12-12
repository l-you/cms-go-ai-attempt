package graphql

import "github.com/vektah/gqlparser/v2/ast"

func tagReadInputPath(name string, path ast.Path) bool {
	var container ast.PathName

	switch name {
	case "adminTag", "adminExternalLink", "publicExternalLink", "adminMediaFile", "mediaDownload":
		container = "selector"
	case "adminTagRevision", "adminExternalLinkRevision", "adminMediaRevision":
		return tagRevisionInputPath(path)
	case "adminTagHistory", "adminExternalLinkHistory", "adminMediaText", "adminMediaHistory":
		container = "scope"
	default:
		return false
	}

	if len(path) != 2 || path[0] != container {
		return false
	}

	return path[1] == ast.PathName("id") || path[1] == ast.PathName("locale")
}

func tagRevisionInputPath(path ast.Path) bool {
	const (
		selectorLeafDepth  = 2
		selectorScopeDepth = 3
	)

	if len(path) < 2 || path[0] != ast.PathName("selector") {
		return false
	}

	switch len(path) {
	case selectorLeafDepth:
		return path[1] == ast.PathName("revisionId")
	case selectorScopeDepth:
		return path[1] == ast.PathName("scope") &&
			(path[2] == ast.PathName("id") || path[2] == ast.PathName("locale"))
	default:
		return false
	}
}
