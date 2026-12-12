package graphql

import (
	"context"
	"fmt"
	"strconv"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/transport/graphql/model"
)

func (query *queryResolver) AdminPostHistory(
	ctx context.Context, input model.PostHistoryScope, first int, after *string,
) (*model.PostHistoryPage, error) {
	if query.postHistory == nil {
		return nil, internalFaultError{}
	}

	page, err := query.postHistory.List(ctx, currentAuthorization(ctx), corePostHistoryScope(input), first, after)
	if err != nil {
		return nil, fmt.Errorf("read editorial post history: %w", err)
	}

	entries := make([]model.PostHistoryEntry, 0, len(page.Entries))

	for _, item := range page.Entries {
		entry, err := wirePostHistoryEntry(item)
		if err != nil {
			return nil, err
		}

		entries = append(entries, entry)
	}

	return &model.PostHistoryPage{Entries: entries, EndCursor: page.EndCursor, HasNextPage: page.HasNextPage}, nil
}

func corePostHistoryScope(input model.PostHistoryScope) application.PostHistoryScope {
	postID, _ := identifier.FromBytes(input.PostID)
	scope := application.PostHistoryScope{PostID: postID, Locale: ""}

	if input.Locale != nil {
		scope.Locale = coreLocale(*input.Locale)
	}

	return scope
}

func wirePostHistoryEntry(entry application.PostHistoryEntry) (model.PostHistoryEntry, error) {
	origin := wirePostHistoryOrigin(entry.Origin)
	saveKind := wirePostHistorySaveKind(entry.SaveKind)

	if origin == "" || saveKind == "" {
		return model.PostHistoryEntry{}, internalFaultError{}
	}

	result := model.PostHistoryEntry{
		RevisionID: entry.Head.RevisionID.Bytes(), Sequence: strconv.FormatInt(entry.Head.Version, 10),
		CreatedAt: entry.CreatedAt, Origin: origin, SaveKind: saveKind,
		SourceRevisionID: nil, SourceChangeID: nil,
		IsCurrentDraft: entry.IsCurrentDraft, IsCurrentPublished: entry.IsCurrentPublished,
	}
	assignEditorID(&result.SourceRevisionID, entry.SourceRevisionID)
	assignEditorID(&result.SourceChangeID, entry.SourceChangeID)

	return result, nil
}

func wirePostHistoryOrigin(origin application.PostRevisionOrigin) model.PostRevisionOrigin {
	switch origin {
	case application.PostRevisionHuman:
		return model.PostRevisionOriginHuman
	case application.PostRevisionAI:
		return model.PostRevisionOriginAi
	case application.PostRevisionImport:
		return model.PostRevisionOriginImport
	default:
		return ""
	}
}

func wirePostHistorySaveKind(kind application.PostRevisionSaveKind) model.PostRevisionSaveKind {
	switch kind {
	case application.PostRevisionAutosave:
		return model.PostRevisionSaveKindAutosave
	case application.PostRevisionManual:
		return model.PostRevisionSaveKindManual
	case application.PostRevisionRestore:
		return model.PostRevisionSaveKindRestore
	case application.PostRevisionPublish:
		return model.PostRevisionSaveKindPublish
	default:
		return ""
	}
}

func postHistoryComplexity(child int, _ model.PostHistoryScope, first int, _ *string) int {
	if first < 1 || first > application.MaxPostHistoryPageSize {
		return 1 + child
	}

	return 1 + first*child
}
