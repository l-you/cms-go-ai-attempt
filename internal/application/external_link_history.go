package application

import (
	"context"
	"errors"
	"fmt"

	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

// MaxExternalLinkHistoryPageSize bounds the number of revision summaries per page.
const MaxExternalLinkHistoryPageSize = 100

// ErrInvalidExternalLinkHistoryPage identifies an invalid history scope or pagination request.
var ErrInvalidExternalLinkHistoryPage = errors.New("invalid external link history page")

// ExternalLinkHistoryScope identifies shared history or one exact localized history.
type ExternalLinkHistoryScope struct {
	LinkID identifier.ID
	Locale locale.Code
}

// History checks editorial authority before reading one exact revision scope.
func (service *AdminExternalLinks) History(
	ctx context.Context, authorization Authorization, scope ExternalLinkHistoryScope, first int, after *string,
) (MetadataHistoryPage, error) {
	page, err := readMetadataHistory(ctx, authorization, metadataHistoryRequest{
		scope: metadataReadScope{subject: externalLinkMetadataSubject, id: scope.LinkID, locale: scope.Locale},
		first: first, maximum: MaxExternalLinkHistoryPageSize, after: after,
	}, func(readContext context.Context, before MetadataHead, limit int32) ([]MetadataHistoryEntry, error) {
		return service.store.ListExternalLinkHistory(readContext, scope.LinkID, scope.Locale, before.Version, limit)
	})
	if errors.Is(err, errInvalidMetadataHistoryPage) {
		return MetadataHistoryPage{}, ErrInvalidExternalLinkHistoryPage
	}

	if err != nil {
		return MetadataHistoryPage{}, fmt.Errorf("list editorial link history: %w", err)
	}

	return page, nil
}
