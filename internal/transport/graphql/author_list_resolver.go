package graphql

import (
	"context"
	"fmt"

	"github.com/RevoTale/cms-go/internal/transport/graphql/model"
)

func (query *queryResolver) AdminAuthors(
	ctx context.Context, code model.Locale, first int, after *string,
) (*model.AdminAuthorListPage, error) {
	if query.adminAuthors == nil {
		return nil, internalFaultError{}
	}

	page, err := query.adminAuthors.List(ctx, currentAuthorization(ctx), coreLocale(code), first, after)
	if err != nil {
		return nil, fmt.Errorf("read editorial author index: %w", err)
	}

	result := &model.AdminAuthorListPage{
		Entries:   make([]model.AdminAuthorListEntry, 0, len(page.Entries)),
		EndCursor: page.EndCursor, HasNextPage: page.HasNextPage,
	}

	for _, entry := range page.Entries {
		result.Entries = append(result.Entries, model.AdminAuthorListEntry{
			ID: entry.ID.Bytes(), Slug: entry.Slug, Name: entry.Name, Retired: entry.Retired,
		})
	}

	return result, nil
}

func authorListComplexity(child int, _ model.Locale, first int, _ *string) int {
	return authorPageComplexity(child, first)
}
