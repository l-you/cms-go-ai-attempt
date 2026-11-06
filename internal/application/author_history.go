package application

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

// MaxAuthorHistoryPage bounds the number of history summaries in an editorial response.
const MaxAuthorHistoryPage = 100

// ErrInvalidAuthorHistoryPage identifies an invalid scope, page size or continuation.
var ErrInvalidAuthorHistoryPage = errors.New("invalid author history page")

// MetadataAction matches the closed metadata_changes.action storage values.
type MetadataAction int16

// Metadata actions retain the database's stable numeric mapping.
const (
	MetadataCreate  MetadataAction = 1
	MetadataUpdate  MetadataAction = 2
	MetadataRestore MetadataAction = 3
	MetadataDelete  MetadataAction = 4
)

// AuthorHistoryScope selects shared history with a zero locale, or one exact locale.
type AuthorHistoryScope struct {
	AuthorID identifier.ID
	Locale   locale.Code
}

func (scope AuthorHistoryScope) valid() bool {
	canonical, _ := locale.Parse(string(scope.Locale))

	return scope.AuthorID.IsV7() && scope.Locale == canonical
}

// AuthorHistoryEntry is the small immutable summary of an accepted revision.
type AuthorHistoryEntry struct {
	Head      AuthorHead
	Action    MetadataAction
	CreatedAt time.Time
}

// AuthorHistoryPage holds one bounded page and its continuation position.
type AuthorHistoryPage struct {
	Entries     []AuthorHistoryEntry
	EndCursor   *string
	HasNextPage bool
}

// History authorizes the read, validates the cursor, and loads at most one page plus a lookahead.
func (service *AdminAuthors) History(
	ctx context.Context, authorization Authorization, scope AuthorHistoryScope, first int, after *string,
) (AuthorHistoryPage, error) {
	err := requireAuthorRead(ctx, authorization)
	if err != nil {
		return AuthorHistoryPage{}, err
	}

	if !scope.valid() || first < 1 || first > MaxAuthorHistoryPage {
		return AuthorHistoryPage{}, ErrInvalidAuthorHistoryPage
	}

	before, err := decodeAuthorHistoryCursor(scope, after)
	if err != nil {
		return AuthorHistoryPage{}, err
	}

	entries, err := service.store.ListAuthorHistory(ctx, scope, before, int32(first)+1)
	if err != nil {
		return AuthorHistoryPage{}, fmt.Errorf("list editorial author history: %w", err)
	}

	page := AuthorHistoryPage{Entries: entries, EndCursor: nil, HasNextPage: len(entries) > first}
	if page.HasNextPage {
		page.Entries = entries[:first]
	}

	if len(page.Entries) != 0 {
		cursor := encodeAuthorHistoryCursor(scope, page.Entries[len(page.Entries)-1].Head)
		page.EndCursor = &cursor
	}

	return page, nil
}
