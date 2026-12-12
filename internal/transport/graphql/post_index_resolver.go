package graphql

import (
	"context"
	"fmt"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/transport/graphql/model"
)

func (query *queryResolver) AdminPosts(
	ctx context.Context, filter model.AdminPostFilter, first int, after *string,
) (*model.AdminPostListPage, error) {
	if query.postEditor == nil {
		return nil, internalFaultError{}
	}

	page, err := query.postEditor.List(ctx, currentAuthorization(ctx), postIndexFilter(filter), first, after)
	if err != nil {
		return nil, fmt.Errorf("read editorial posts: %w", err)
	}

	entries := make([]model.AdminPostListEntry, 0, len(page.Entries))

	for _, row := range page.Entries {
		kind := model.PostKindShort
		if row.Kind == content.KindLong {
			kind = model.PostKindLong
		}

		entries = append(entries, model.AdminPostListEntry{
			ID: row.Position.ID.Bytes(), UpdatedAt: row.Position.UpdatedAt.UTC(),
			Title: row.Title, Slug: row.Slug, Kind: kind, Published: row.Published,
		})
	}

	return &model.AdminPostListPage{Entries: entries, EndCursor: page.EndCursor, HasNextPage: page.HasNextPage}, nil
}

func postIndexFilter(input model.AdminPostFilter) application.PostIndexFilter {
	author, authorValid := optionalPostMediaID(input.AuthorID)

	tag, tagValid := optionalPostMediaID(input.TagID)
	if !authorValid || !tagValid {
		var invalid application.PostIndexFilter

		return invalid
	}

	var kind content.PostKind

	if input.Kind != nil {
		switch *input.Kind {
		case model.PostKindShort:
			kind = content.KindShort
		case model.PostKindLong:
			kind = content.KindLong
		}
	}

	return application.PostIndexFilter{
		Locale: coreLocale(input.Locale), Search: optionalDraftText(input.Search), Kind: kind,
		Published: input.Published, Author: author, Tag: tag,
	}
}

func postIndexComplexity(child int, _ model.AdminPostFilter, first int, _ *string) int {
	return metadataPageComplexity(child, first, application.MaxPostIndexPageSize)
}
