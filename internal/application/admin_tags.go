package application

import (
	"context"
	"fmt"

	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

// AdminTagTranslation contains one stored locale and its optimistic edit head.
type AdminTagTranslation struct {
	Text content.TagTranslation
	Head MetadataHead
}

// AdminTag contains shared fields and an optional exact-locale translation.
type AdminTag struct {
	ID          identifier.ID
	Identifier  content.TagIdentifier
	Retired     bool
	Head        MetadataHead
	Translation *AdminTagTranslation
}

// AdminTagStore loads both tag scopes from a single database snapshot.
type AdminTagStore interface {
	FindTagRevision(ctx context.Context, scope TagHistoryScope, revisionID identifier.ID) (TagRevision, bool, error)
	ListTagHistory(ctx context.Context, scope TagHistoryScope, before MetadataHead, limit int32) ([]TagHistoryEntry, error)
	FindAdminTag(ctx context.Context, tagID identifier.ID, code locale.Code) (AdminTag, bool, error)
	ListAdminTags(ctx context.Context, code locale.Code, after identifier.ID, limit int32) ([]AdminTagListEntry, error)
}

// AdminTags owns protected editorial tag reads.
type AdminTags struct{ store AdminTagStore }

// NewAdminTags binds editorial tag lookup to its read port.
func NewAdminTags(store AdminTagStore) *AdminTags { return &AdminTags{store: store} }

// ByID checks editorial authority before reading current shared and localized heads.
func (service *AdminTags) ByID(
	ctx context.Context, authorization Authorization, tagID identifier.ID, code locale.Code,
) (AdminTag, bool, error) {
	err := requireEditorialRead(ctx, authorization)
	if err != nil {
		return AdminTag{}, false, err
	}

	canonical, _ := locale.Parse(string(code))
	if canonical == "" || !tagID.IsV7() {
		var absent AdminTag

		return absent, false, nil
	}

	tag, found, err := service.store.FindAdminTag(ctx, tagID, canonical)
	if err != nil {
		return AdminTag{}, false, fmt.Errorf("find editorial tag: %w", err)
	}

	return tag, found, nil
}
