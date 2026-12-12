package graphql

import (
	"context"
	"fmt"
	"strconv"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/transport/graphql/model"
)

func (query *queryResolver) AdminMedia(
	ctx context.Context, code model.Locale, first int, after *string,
) (*model.AdminMediaListPage, error) {
	if query.adminMedia == nil {
		return nil, internalFaultError{}
	}

	page, err := query.adminMedia.List(ctx, currentAuthorization(ctx), coreLocale(code), first, after)
	if err != nil {
		return nil, fmt.Errorf("read editorial media library: %w", err)
	}

	result := &model.AdminMediaListPage{
		Entries:   make([]model.AdminMediaListEntry, 0, len(page.Entries)),
		EndCursor: page.EndCursor, HasNextPage: page.HasNextPage,
	}

	for _, entry := range page.Entries {
		result.Entries = append(result.Entries, wireMediaListEntry(entry))
	}

	return result, nil
}

func mediaListComplexity(child int, _ model.Locale, first int, _ *string) int {
	return metadataPageComplexity(child, first, application.MaxMediaPageSize)
}

func wireMediaListEntry(entry application.AdminMediaListEntry) model.AdminMediaListEntry {
	return model.AdminMediaListEntry{
		ID: entry.ID.Bytes(), Filename: entry.Filename, Alt: entry.Alt, ContentType: entry.MIME,
		ByteLength: strconv.FormatInt(entry.ByteLength, 10), Width: int(entry.Width), Height: int(entry.Height),
	}
}

func (query *queryResolver) AdminMediaFile(
	ctx context.Context, selector model.AdminMediaFileSelector,
) (*model.AdminMediaListEntry, error) {
	if query.adminMedia == nil {
		return nil, internalFaultError{}
	}

	mediaID, _ := identifier.FromBytes(selector.ID)

	entry, found, err := query.adminMedia.File(ctx, currentAuthorization(ctx), application.MediaTextScope{
		MediaID: mediaID, Locale: coreLocale(selector.Locale),
	})
	if err != nil {
		return nil, fmt.Errorf("read selected media file: %w", err)
	}

	if !found {
		var absent *model.AdminMediaListEntry

		return absent, nil
	}

	result := wireMediaListEntry(entry)

	return &result, nil
}
