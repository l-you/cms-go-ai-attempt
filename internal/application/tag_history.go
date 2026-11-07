package application

import (
	"context"
	"errors"
	"fmt"

	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

// ErrInvalidTagHistoryPage identifies an invalid tag scope, page size or continuation.
var ErrInvalidTagHistoryPage = errors.New("invalid tag history page")

// TagHistoryScope selects shared history with a zero locale, or one exact stored locale.
type TagHistoryScope struct {
	TagID  identifier.ID
	Locale locale.Code
}

func (scope TagHistoryScope) metadataScope() metadataReadScope {
	return metadataReadScope{subject: tagMetadataSubject, id: scope.TagID, locale: scope.Locale}
}

// TagHistoryEntry contains one small immutable metadata summary.
type TagHistoryEntry = MetadataHistoryEntry

// TagHistoryPage contains one bounded tag history page.
type TagHistoryPage = MetadataHistoryPage

// History checks editorial authority before validating and reading the exact tag scope.
func (service *AdminTags) History(
	ctx context.Context, authorization Authorization, scope TagHistoryScope, first int, after *string,
) (TagHistoryPage, error) {
	page, err := readMetadataHistory(ctx, authorization, metadataHistoryRequest{
		scope: scope.metadataScope(), first: first, maximum: MaxTagPageSize, after: after,
	}, func(readContext context.Context, before MetadataHead, limit int32) ([]MetadataHistoryEntry, error) {
		return service.store.ListTagHistory(readContext, scope, before, limit)
	})
	if errors.Is(err, errInvalidMetadataHistoryPage) {
		return TagHistoryPage{}, ErrInvalidTagHistoryPage
	}

	if err != nil {
		return TagHistoryPage{}, fmt.Errorf("list editorial tag history: %w", err)
	}

	return page, nil
}
