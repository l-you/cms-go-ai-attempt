package application

import (
	"context"
	"errors"
	"fmt"

	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/locale"
	"github.com/RevoTale/cms-go/internal/core/media"
)

// MaxMediaHistoryPageSize bounds metadata history independently of total revisions.
const MaxMediaHistoryPageSize = 50

// ErrInvalidMediaHistoryPage rejects invalid scope, page size and cursor.
var ErrInvalidMediaHistoryPage = errors.New("invalid media history page")

// MediaTextScope selects one media record and one exact locale.
type MediaTextScope struct {
	MediaID identifier.ID
	Locale  locale.Code
}

func (scope MediaTextScope) metadataScope() metadataReadScope {
	return metadataReadScope{subject: mediaMetadataSubject, id: scope.MediaID, locale: scope.Locale}
}

func (scope MediaTextScope) valid() bool {
	return scope.Locale != "" && scope.metadataScope().valid()
}

// AdminMediaText contains the editable text and its optimistic head.
type AdminMediaText struct {
	Text media.LocalizedText
	Head MetadataHead
}

// MediaTextRevision is one immutable snapshot and its optional restore source.
type MediaTextRevision struct {
	Text         media.LocalizedText
	Summary      MetadataHistoryEntry
	RestoredFrom *MetadataHead
}

// AdminMediaStore reads current and historical text for an exact media scope.
type AdminMediaStore interface {
	FindAdminMediaFile(ctx context.Context, scope MediaTextScope) (AdminMediaListEntry, bool, error)
	ListAdminMedia(ctx context.Context, code locale.Code, after identifier.ID, limit int32) ([]AdminMediaListEntry, error)
	FindAdminMediaText(ctx context.Context, scope MediaTextScope) (AdminMediaText, bool, error)
	ListMediaHistory(
		ctx context.Context, scope MediaTextScope, before MetadataHead, limit int32,
	) ([]MetadataHistoryEntry, error)
	FindMediaRevision(ctx context.Context, scope MediaTextScope, revisionID identifier.ID) (MediaTextRevision, bool, error)
}

// AdminMedia owns protected media metadata reads.
type AdminMedia struct{ store AdminMediaStore }

// NewAdminMedia binds editorial media reads.
func NewAdminMedia(store AdminMediaStore) *AdminMedia {
	return &AdminMedia{store: store}
}

// Current returns the current text and head for one exact live media scope.
func (service *AdminMedia) Current(
	ctx context.Context, authorization Authorization, scope MediaTextScope,
) (AdminMediaText, bool, error) {
	_, err := requireMediaAuthority(ctx, authorization)
	if err != nil {
		return AdminMediaText{}, false, err
	}

	if !scope.valid() {
		var absent AdminMediaText

		return absent, false, nil
	}

	text, found, err := service.store.FindAdminMediaText(ctx, scope)
	if err != nil {
		return AdminMediaText{}, false, fmt.Errorf("read current media text: %w", err)
	}

	return text, found, nil
}

// History returns one bounded page of revisions for one authorized scope.
func (service *AdminMedia) History(
	ctx context.Context, authorization Authorization, scope MediaTextScope, first int, after *string,
) (MetadataHistoryPage, error) {
	_, err := requireMediaAuthority(ctx, authorization)
	if err != nil {
		return MetadataHistoryPage{}, err
	}

	if !scope.valid() {
		return MetadataHistoryPage{}, ErrInvalidMediaHistoryPage
	}

	page, err := readAuthorizedMetadataHistory(ctx, metadataHistoryRequest{
		scope: scope.metadataScope(), first: first, maximum: MaxMediaHistoryPageSize, after: after,
	}, func(readContext context.Context, before MetadataHead, limit int32) ([]MetadataHistoryEntry, error) {
		return service.store.ListMediaHistory(readContext, scope, before, limit)
	})
	if errors.Is(err, errInvalidMetadataHistoryPage) {
		return MetadataHistoryPage{}, ErrInvalidMediaHistoryPage
	}

	if err != nil {
		return MetadataHistoryPage{}, fmt.Errorf("read media history: %w", err)
	}

	return page, nil
}

// Revision reads one exact historical snapshot after checking media authority.
func (service *AdminMedia) Revision(
	ctx context.Context, authorization Authorization, scope MediaTextScope, revisionID identifier.ID,
) (MediaTextRevision, bool, error) {
	_, err := requireMediaAuthority(ctx, authorization)
	if err != nil {
		return MediaTextRevision{}, false, err
	}

	if !scope.valid() || !revisionID.IsV7() {
		var absent MediaTextRevision

		return absent, false, nil
	}

	revision, found, err := service.store.FindMediaRevision(ctx, scope, revisionID)
	if err != nil {
		return MediaTextRevision{}, false, fmt.Errorf("read media snapshot: %w", err)
	}

	return revision, found, nil
}
