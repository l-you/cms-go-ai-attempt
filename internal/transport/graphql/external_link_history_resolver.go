package graphql

import (
	"context"
	"fmt"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/transport/graphql/model"
)

func (query *queryResolver) AdminExternalLinkHistory(
	ctx context.Context, input model.ExternalLinkHistoryScope, first int, after *string,
) (*model.ExternalLinkHistoryPage, error) {
	if query.adminLinks == nil {
		return nil, internalFaultError{}
	}

	page, err := query.adminLinks.History(
		ctx, currentAuthorization(ctx), coreExternalLinkHistoryScope(input), first, after,
	)
	if err != nil {
		return nil, fmt.Errorf("read editorial link history: %w", err)
	}

	entries, err := wireExternalLinkHistory(page.Entries)
	if err != nil {
		return nil, err
	}

	return &model.ExternalLinkHistoryPage{Entries: entries, EndCursor: page.EndCursor, HasNextPage: page.HasNextPage}, nil
}

func coreExternalLinkHistoryScope(input model.ExternalLinkHistoryScope) application.ExternalLinkHistoryScope {
	linkID, _ := identifier.FromBytes(input.ID)
	scope := application.ExternalLinkHistoryScope{LinkID: linkID, Locale: ""}

	if input.Locale != nil {
		scope.Locale = coreLocale(*input.Locale)
	}

	return scope
}

func wireExternalLinkHistory(entries []application.MetadataHistoryEntry) ([]model.ExternalLinkHistoryEntry, error) {
	result := make([]model.ExternalLinkHistoryEntry, 0, len(entries))

	for _, entry := range entries {
		item, err := wireExternalLinkHistoryEntry(entry)
		if err != nil {
			return nil, err
		}

		result = append(result, item)
	}

	return result, nil
}

func wireExternalLinkHistoryEntry(entry application.MetadataHistoryEntry) (model.ExternalLinkHistoryEntry, error) {
	action, err := wireMetadataAction(entry.Action)
	if err != nil {
		return model.ExternalLinkHistoryEntry{}, err
	}

	return model.ExternalLinkHistoryEntry{
		Head: wireExternalLinkHead(entry.Head), Action: action, CreatedAt: entry.CreatedAt,
	}, nil
}

func externalLinkHistoryComplexity(child int, _ model.ExternalLinkHistoryScope, first int, _ *string) int {
	if first < 1 || first > application.MaxExternalLinkHistoryPageSize {
		return 1 + child
	}

	return 1 + first*child
}
