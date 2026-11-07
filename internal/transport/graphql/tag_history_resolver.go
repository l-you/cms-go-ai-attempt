package graphql

import (
	"context"
	"fmt"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/transport/graphql/model"
)

func (query *queryResolver) AdminTagHistory(
	ctx context.Context, input model.TagHistoryScope, first int, after *string,
) (*model.TagHistoryPage, error) {
	if query.adminTags == nil {
		return nil, internalFaultError{}
	}

	page, err := query.adminTags.History(ctx, currentAuthorization(ctx), coreTagHistoryScope(input), first, after)
	if err != nil {
		return nil, fmt.Errorf("read editorial tag history: %w", err)
	}

	result := &model.TagHistoryPage{
		Entries:   make([]model.TagHistoryEntry, 0, len(page.Entries)),
		EndCursor: page.EndCursor, HasNextPage: page.HasNextPage,
	}

	for _, entry := range page.Entries {
		wireEntry, err := wireTagHistoryEntry(entry)
		if err != nil {
			return nil, err
		}

		result.Entries = append(result.Entries, wireEntry)
	}

	return result, nil
}

func coreTagHistoryScope(input model.TagHistoryScope) application.TagHistoryScope {
	tagID, _ := identifier.FromBytes(input.ID)
	scope := application.TagHistoryScope{TagID: tagID, Locale: ""}

	if input.Locale != nil {
		scope.Locale = coreLocale(*input.Locale)
	}

	return scope
}

func tagHistoryComplexity(child int, _ model.TagHistoryScope, first int, _ *string) int {
	return tagPageComplexity(child, first)
}

func wireTagHistoryEntry(entry application.TagHistoryEntry) (model.TagHistoryEntry, error) {
	action, err := wireMetadataAction(entry.Action)
	if err != nil {
		return model.TagHistoryEntry{}, err
	}

	return model.TagHistoryEntry{Head: wireTagHead(entry.Head), Action: action, CreatedAt: entry.CreatedAt}, nil
}
