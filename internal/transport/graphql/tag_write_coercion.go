package graphql

import (
	"slices"

	"github.com/vektah/gqlparser/v2/ast"
)

const (
	tagIdentifierMutation         = "editTagIdentifier"
	tagTitleMutation              = "editTagTitle"
	tagLocaleMutation             = "addTagLocale"
	tagSharedRestoreMutation      = "restoreTagShared"
	tagTranslationRestoreMutation = "restoreTagTranslation"
	tagRetireMutation             = "retireTag"
)

func externalLinkWriteInputPath(path ast.Path) bool {
	if externalLinkRestoreInputPath(path) {
		return true
	}

	return len(path) == 1 && slices.Contains([]ast.PathElement{
		ast.PathName("linkId"), ast.PathName("locale"), ast.PathName("title"), ast.PathName("targetUrl"),
	}, path[0])
}

func externalLinkRestoreInputPath(path ast.Path) bool {
	if len(path) == 2 && path[0] == ast.PathName("target") {
		switch path[1] {
		case ast.PathName("linkId"), ast.PathName("locale"), ast.PathName("expectedRevisionId"),
			ast.PathName("expectedVersion"):
			return true
		}
	}

	return len(path) == 1 && (path[0] == ast.PathName("commandId") ||
		path[0] == ast.PathName("sourceRevisionId") || path[0] == ast.PathName("target"))
}

func tagWriteInputPath(name string, path ast.Path) bool {
	if len(path) == 2 && path[0] == ast.PathName("target") {
		return slices.Contains(tagWriteTargetFields(name), path[1])
	}

	return len(path) == 1 && slices.Contains(tagWriteRootFields(name), path[0])
}

func tagWriteTargetFields(name string) []ast.PathElement {
	switch name {
	case tagTitleMutation, tagTranslationRestoreMutation:
		return []ast.PathElement{ast.PathName("tagId"), ast.PathName("locale"),
			ast.PathName("expectedRevisionId"), ast.PathName("expectedVersion")}
	case tagIdentifierMutation, tagSharedRestoreMutation, tagRetireMutation:
		return []ast.PathElement{ast.PathName("tagId"), ast.PathName("expectedRevisionId"), ast.PathName("expectedVersion")}
	default:
		return nil
	}
}

func tagWriteRootFields(name string) []ast.PathElement {
	const (
		command ast.PathName = "commandId"
		target  ast.PathName = "target"
	)

	switch name {
	case tagIdentifierMutation:
		return []ast.PathElement{command, target, ast.PathName("identifier")}
	case tagTitleMutation:
		return []ast.PathElement{command, target, ast.PathName("title")}
	case tagSharedRestoreMutation, tagTranslationRestoreMutation:
		return []ast.PathElement{command, target, ast.PathName("sourceRevisionId")}
	case tagRetireMutation:
		return []ast.PathElement{command, target}
	case tagLocaleMutation:
		return []ast.PathElement{command, ast.PathName("tagId"), ast.PathName("locale"), ast.PathName("title")}
	default:
		return nil
	}
}
