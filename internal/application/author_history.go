package application

import (
	"context"
	"errors"
	"fmt"

	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

// MaxAuthorPageSize bounds the number of author rows or revision summaries in a response.
const MaxAuthorPageSize = 100

// ErrInvalidAuthorHistoryPage identifies an invalid scope, page size or continuation.
var ErrInvalidAuthorHistoryPage = errors.New("invalid author history page")

// AuthorHistoryScope selects shared history with a zero locale, or one exact locale.
type AuthorHistoryScope struct {
	AuthorID identifier.ID
	Locale   locale.Code
}

func (scope AuthorHistoryScope) metadataScope() metadataReadScope {
	return metadataReadScope{subject: authorMetadataSubject, id: scope.AuthorID, locale: scope.Locale}
}

func (scope AuthorHistoryScope) valid() bool { return scope.metadataScope().valid() }

// AuthorHistoryEntry preserves the existing author summary interface.
type AuthorHistoryEntry = MetadataHistoryEntry

// AuthorHistoryPage preserves the existing author page interface.
type AuthorHistoryPage = MetadataHistoryPage

// History reads bounded immutable summaries in the exact author scope.
func (service *AdminAuthors) History(
	ctx context.Context, authorization Authorization, scope AuthorHistoryScope, first int, after *string,
) (AuthorHistoryPage, error) {
	page, err := readMetadataHistory(ctx, authorization, metadataHistoryRequest{
		scope: scope.metadataScope(), first: first, maximum: MaxAuthorPageSize, after: after,
	}, func(readContext context.Context, before MetadataHead, limit int32) ([]MetadataHistoryEntry, error) {
		return service.store.ListAuthorHistory(readContext, scope, before, limit)
	})
	if errors.Is(err, errInvalidMetadataHistoryPage) {
		return AuthorHistoryPage{}, ErrInvalidAuthorHistoryPage
	}

	if err != nil {
		return AuthorHistoryPage{}, fmt.Errorf("list editorial author history: %w", err)
	}

	return page, nil
}
