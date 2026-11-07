package application

import (
	"context"
	"errors"
	"fmt"

	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

// MaxTagPageSize bounds the editorial tag index independently of its total row count.
const MaxTagPageSize = 100

// ErrInvalidTagListPage identifies an invalid locale, page size or continuation.
var ErrInvalidTagListPage = errors.New("invalid tag list page")

// AdminTagListEntry contains shared identity and an optional exact-locale title.
type AdminTagListEntry struct {
	ID         identifier.ID
	Identifier content.TagIdentifier
	Title      *string
	Retired    bool
}

// AdminTagListPage is a bounded keyset page ordered by stable tag ID.
type AdminTagListPage struct {
	Entries     []AdminTagListEntry
	EndCursor   *string
	HasNextPage bool
}

// List checks editorial authority before decoding the tag/locale-bound continuation.
func (service *AdminTags) List(
	ctx context.Context, authorization Authorization, code locale.Code, first int, after *string,
) (AdminTagListPage, error) {
	page, err := readMetadataIndex(ctx, authorization, metadataIndexRequest{
		kind: tagMetadataSubject, code: code, first: first, maximum: MaxTagPageSize, after: after,
	}, service.store.ListAdminTags)
	if errors.Is(err, errInvalidMetadataIndexPage) {
		return AdminTagListPage{}, ErrInvalidTagListPage
	}

	if err != nil {
		return AdminTagListPage{}, fmt.Errorf("list editorial tags: %w", err)
	}

	return AdminTagListPage{Entries: page.entries, EndCursor: page.cursor, HasNextPage: page.more}, nil
}

func (entry AdminTagListEntry) metadataIndexID() identifier.ID { return entry.ID }
