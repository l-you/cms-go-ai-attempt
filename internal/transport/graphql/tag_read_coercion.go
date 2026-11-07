package graphql

import "github.com/vektah/gqlparser/v2/ast"

func tagReadInputPath(name string, path ast.Path) bool {
	if name != "adminTag" || len(path) != 2 || path[0] != ast.PathName("selector") {
		return false
	}

	return path[1] == ast.PathName("id") || path[1] == ast.PathName("locale")
}
