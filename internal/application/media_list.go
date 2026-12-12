package application

import (
	"context"
	"errors"
	"fmt"

	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

// MaxMediaPageSize bounds the editorial media library.
const MaxMediaPageSize = 100

// ErrInvalidMediaListPage identifies an invalid locale, page size or continuation.
var ErrInvalidMediaListPage = errors.New("invalid media list page")

// AdminMediaListEntry contains one finalized live medium with optional exact-locale text.
type AdminMediaListEntry struct {
	ID         identifier.ID
	Filename   string
	Alt        *string
	MIME       string
	ByteLength int64
	Width      int32
	Height     int32
}

// AdminMediaListPage is a bounded stable-ID page suitable for media selection.
type AdminMediaListPage struct {
	Entries     []AdminMediaListEntry
	EndCursor   *string
	HasNextPage bool
}

// List requires media authority before decoding the media/locale-bound continuation.
func (service *AdminMedia) List(
	ctx context.Context, authorization Authorization, code locale.Code, first int, after *string,
) (AdminMediaListPage, error) {
	_, err := requireMediaAuthority(ctx, authorization)
	if err != nil {
		return AdminMediaListPage{}, err
	}

	page, err := readAuthorizedMetadataIndex(ctx, metadataIndexRequest{
		kind: mediaMetadataSubject, code: code, first: first, maximum: MaxMediaPageSize, after: after,
	}, service.store.ListAdminMedia)
	if errors.Is(err, errInvalidMetadataIndexPage) {
		return AdminMediaListPage{}, ErrInvalidMediaListPage
	}

	if err != nil {
		return AdminMediaListPage{}, fmt.Errorf("list editorial media: %w", err)
	}

	return AdminMediaListPage(page), nil
}

func (entry AdminMediaListEntry) metadataIndexID() identifier.ID { return entry.ID }

// File resolves one live selection independently of library pagination.
func (service *AdminMedia) File(
	ctx context.Context, authorization Authorization, scope MediaTextScope,
) (AdminMediaListEntry, bool, error) {
	var absent AdminMediaListEntry

	_, err := requireMediaAuthority(ctx, authorization)
	if err != nil {
		return absent, false, err
	}

	if !scope.valid() {
		return absent, false, nil
	}

	entry, found, err := service.store.FindAdminMediaFile(ctx, scope)
	if err != nil {
		return absent, false, fmt.Errorf("read editorial media file: %w", err)
	}

	return entry, found, nil
}
