package graphql

import (
	"context"
	"fmt"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/transport/graphql/model"
)

func (query *queryResolver) AdminExternalLinks(
	ctx context.Context, code model.Locale, first int, after *string,
) (*model.AdminExternalLinkListPage, error) {
	if query.adminLinks == nil {
		return nil, internalFaultError{}
	}

	page, err := query.adminLinks.List(ctx, currentAuthorization(ctx), coreLocale(code), first, after)
	if err != nil {
		return nil, fmt.Errorf("read editorial external-link index: %w", err)
	}

	return &model.AdminExternalLinkListPage{
		Entries: wireExternalLinkEntries(page.Entries), EndCursor: page.EndCursor, HasNextPage: page.HasNextPage,
	}, nil
}

func wireExternalLinkEntries(entries []application.AdminExternalLinkListEntry) []model.AdminExternalLinkListEntry {
	result := make([]model.AdminExternalLinkListEntry, len(entries))
	for index, entry := range entries {
		result[index] = model.AdminExternalLinkListEntry{
			ID: entry.ID.Bytes(), TargetURL: entry.Target.String(), Title: entry.Title, Retired: entry.Retired,
		}
	}

	return result
}

func externalLinkListComplexity(child int, _ model.Locale, first int, _ *string) int {
	return metadataPageComplexity(child, first, application.MaxExternalLinkPageSize)
}
