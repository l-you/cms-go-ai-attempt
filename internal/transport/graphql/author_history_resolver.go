package graphql

import (
	"context"
	"fmt"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/transport/graphql/model"
)

func (query *queryResolver) AdminAuthorHistory(
	ctx context.Context, input model.AuthorHistoryScope, first int, after *string,
) (*model.AuthorHistoryPage, error) {
	if query.adminAuthors == nil {
		return nil, internalFaultError{}
	}

	page, err := query.adminAuthors.History(ctx, currentAuthorization(ctx), coreAuthorHistoryScope(input), first, after)
	if err != nil {
		return nil, fmt.Errorf("read editorial author history: %w", err)
	}

	result := &model.AuthorHistoryPage{
		Entries:   make([]model.AuthorHistoryEntry, 0, len(page.Entries)),
		EndCursor: page.EndCursor, HasNextPage: page.HasNextPage,
	}

	for _, entry := range page.Entries {
		wireEntry, err := wireAuthorHistoryEntry(entry)
		if err != nil {
			return nil, err
		}

		result.Entries = append(result.Entries, wireEntry)
	}

	return result, nil
}

func coreAuthorHistoryScope(input model.AuthorHistoryScope) application.AuthorHistoryScope {
	authorID, _ := identifier.FromBytes(input.ID)

	scope := application.AuthorHistoryScope{AuthorID: authorID, Locale: ""}
	if input.Locale != nil {
		scope.Locale = coreLocale(*input.Locale)
	}

	return scope
}

func wireAuthorHistoryEntry(entry application.AuthorHistoryEntry) (model.AuthorHistoryEntry, error) {
	action, err := wireMetadataAction(entry.Action)
	if err != nil {
		return model.AuthorHistoryEntry{}, err
	}

	return model.AuthorHistoryEntry{
		Head: wireAuthorHead(entry.Head), Action: action, CreatedAt: entry.CreatedAt,
	}, nil
}

func wireMetadataAction(action application.MetadataAction) (model.MetadataAction, error) {
	switch action {
	case application.MetadataCreate:
		return model.MetadataActionCreate, nil
	case application.MetadataUpdate:
		return model.MetadataActionUpdate, nil
	case application.MetadataRestore:
		return model.MetadataActionRestore, nil
	case application.MetadataDelete:
		return model.MetadataActionDelete, nil
	default:
		return "", internalFaultError{}
	}
}

func authorHistoryComplexity(child int, _ model.AuthorHistoryScope, first int, _ *string) int {
	return authorPageComplexity(child, first)
}

func authorPageComplexity(child, first int) int {
	if first < 1 || first > application.MaxAuthorPageSize {
		return 1 + child
	}

	return 1 + first*child
}
