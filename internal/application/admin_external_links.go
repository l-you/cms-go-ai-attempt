package application

import (
	"context"
	"fmt"

	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

// AdminExternalLinkTranslation holds the exact stored title and its edit head.
type AdminExternalLinkTranslation struct {
	Text content.ExternalLinkTranslation
	Head MetadataHead
}

// AdminExternalLink contains independent shared and localized heads.
type AdminExternalLink struct {
	ID          identifier.ID
	Target      content.ExternalLinkTarget
	Retired     bool
	Head        MetadataHead
	Translation *AdminExternalLinkTranslation
}

// AdminExternalLinkStore reads editorial link fields in one snapshot.
type AdminExternalLinkStore interface {
	ListAdminExternalLinks(
		ctx context.Context, code locale.Code, after identifier.ID, limit int32,
	) ([]AdminExternalLinkListEntry, error)
	FindAdminExternalLink(ctx context.Context, linkID identifier.ID, code locale.Code) (AdminExternalLink, bool, error)
	FindExternalLinkRevision(
		ctx context.Context, scope ExternalLinkHistoryScope, revisionID identifier.ID,
	) (ExternalLinkRevision, bool, error)
	ListExternalLinkHistory(
		ctx context.Context, linkID identifier.ID, code locale.Code, beforeVersion int64, limit int32,
	) ([]MetadataHistoryEntry, error)
}

// AdminExternalLinks owns authorized editorial link reads.
type AdminExternalLinks struct{ store AdminExternalLinkStore }

// NewAdminExternalLinks binds the protected read port.
func NewAdminExternalLinks(store AdminExternalLinkStore) *AdminExternalLinks {
	return &AdminExternalLinks{store: store}
}

// ByID checks editorial authority before reading the current stored heads.
func (service *AdminExternalLinks) ByID(
	ctx context.Context, authorization Authorization, linkID identifier.ID, code locale.Code,
) (AdminExternalLink, bool, error) {
	err := requireEditorialRead(ctx, authorization)
	if err != nil {
		return AdminExternalLink{}, false, err
	}

	canonical, _ := locale.Parse(string(code))
	if canonical == "" || !linkID.IsV7() {
		var absent AdminExternalLink

		return absent, false, nil
	}

	link, found, err := service.store.FindAdminExternalLink(ctx, linkID, canonical)
	if err != nil {
		return AdminExternalLink{}, false, fmt.Errorf("find editorial external link: %w", err)
	}

	return link, found, nil
}
