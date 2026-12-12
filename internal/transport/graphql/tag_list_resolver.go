package graphql

import (
	"context"
	"fmt"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/transport/graphql/model"
)

func (query *queryResolver) AdminTags(
	ctx context.Context, code model.Locale, first int, after *string,
) (*model.AdminTagListPage, error) {
	if query.adminTags == nil {
		return nil, internalFaultError{}
	}

	page, err := query.adminTags.List(ctx, currentAuthorization(ctx), coreLocale(code), first, after)
	if err != nil {
		return nil, fmt.Errorf("read editorial tag index: %w", err)
	}

	result := &model.AdminTagListPage{
		Entries:   make([]model.AdminTagListEntry, 0, len(page.Entries)),
		EndCursor: page.EndCursor, HasNextPage: page.HasNextPage,
	}

	for _, entry := range page.Entries {
		result.Entries = append(result.Entries, model.AdminTagListEntry{
			ID: entry.ID.Bytes(), Identifier: entry.Identifier.String(), Title: entry.Title, Retired: entry.Retired,
		})
	}

	return result, nil
}

func tagListComplexity(child int, _ model.Locale, first int, _ *string) int {
	return tagPageComplexity(child, first)
}

func tagPageComplexity(child, first int) int {
	return metadataPageComplexity(child, first, application.MaxTagPageSize)
}

func metadataPageComplexity(child, first, maxSize int) int {
	if first < 1 || first > maxSize {
		return 1 + child
	}

	return 1 + first*child
}
