package application

import (
	"context"

	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

// MaxExternalLinkPageSize bounds the editorial external-link index independently of its total row count.
const MaxExternalLinkPageSize = 100

// ErrInvalidExternalLinkListPage identifies an invalid locale, page size or continuation.
var ErrInvalidExternalLinkListPage = errInvalidMetadataIndexPage

// AdminExternalLinkListEntry contains shared identity and an optional exact-locale title.
type AdminExternalLinkListEntry struct {
	ID      identifier.ID
	Target  content.ExternalLinkTarget
	Title   *string
	Retired bool
}

// AdminExternalLinkListPage is a bounded keyset page ordered by stable link ID.
type AdminExternalLinkListPage = MetadataIndexPage[AdminExternalLinkListEntry]

// List checks editorial authority before decoding the link/locale-bound continuation.
func (service *AdminExternalLinks) List(
	ctx context.Context, authorization Authorization, code locale.Code, first int, after *string,
) (AdminExternalLinkListPage, error) {
	return readMetadataIndex(ctx, authorization, metadataIndexRequest{
		kind: externalLinkMetadataSubject, code: code, first: first, maximum: MaxExternalLinkPageSize, after: after,
	}, service.store.ListAdminExternalLinks)
}

func (entry AdminExternalLinkListEntry) metadataIndexID() identifier.ID { return entry.ID }
