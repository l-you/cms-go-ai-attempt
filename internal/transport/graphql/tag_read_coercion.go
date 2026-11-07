package graphql

import "github.com/vektah/gqlparser/v2/ast"

func tagReadInputPath(name string, path ast.Path) bool {
	var container ast.PathName

	switch name {
	case "adminTag":
		container = "selector"
	case "adminTagHistory":
		container = "scope"
	default:
		return false
	}

	if len(path) != 2 || path[0] != container {
		return false
	}

	return path[1] == ast.PathName("id") || path[1] == ast.PathName("locale")
}
