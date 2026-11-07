package application

import (
	"context"
	"errors"
	"fmt"

	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

// ErrInvalidAuthorListPage identifies an invalid locale, page size or continuation.
var ErrInvalidAuthorListPage = errors.New("invalid author list page")

// AdminAuthorListEntry is the shared identity and optional exact-locale display name.
type AdminAuthorListEntry struct {
	ID      identifier.ID
	Slug    string
	Name    *string
	Retired bool
}

// AdminAuthorListPage contains one bounded page ordered by stable author ID.
type AdminAuthorListPage struct {
	Entries     []AdminAuthorListEntry
	EndCursor   *string
	HasNextPage bool
}

// List authorizes the editorial index and validates its locale-bound continuation.
func (service *AdminAuthors) List(
	ctx context.Context, authorization Authorization, code locale.Code, first int, after *string,
) (AdminAuthorListPage, error) {
	page, err := readMetadataIndex(ctx, authorization, metadataIndexRequest{
		kind: authorMetadataSubject, code: code, first: first, maximum: MaxAuthorPageSize, after: after,
	}, service.store.ListAdminAuthors)
	if errors.Is(err, errInvalidMetadataIndexPage) {
		return AdminAuthorListPage{}, ErrInvalidAuthorListPage
	}

	if err != nil {
		return AdminAuthorListPage{}, fmt.Errorf("list editorial authors: %w", err)
	}

	return AdminAuthorListPage{Entries: page.entries, EndCursor: page.cursor, HasNextPage: page.more}, nil
}

func (entry AdminAuthorListEntry) metadataIndexID() identifier.ID { return entry.ID }
