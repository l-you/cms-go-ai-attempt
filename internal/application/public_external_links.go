package application

import (
	"context"
	"fmt"

	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

// PublicExternalLink contains only the fields eligible for public delivery.
type PublicExternalLink struct {
	ID          identifier.ID
	Target      content.ExternalLinkTarget
	Translation content.ExternalLinkTranslation
}

// PublicExternalLinkStore reads a live link and its exact enabled translation.
type PublicExternalLinkStore interface {
	FindPublicExternalLink(ctx context.Context, id identifier.ID, code locale.Code) (PublicExternalLink, bool, error)
}

// PublicExternalLinks owns exact-locale public selection.
type PublicExternalLinks struct{ store PublicExternalLinkStore }

// NewPublicExternalLinks binds the bounded public read port.
func NewPublicExternalLinks(store PublicExternalLinkStore) *PublicExternalLinks {
	return &PublicExternalLinks{store: store}
}

// ByID returns the live link for the requested locale when it is available.
func (service *PublicExternalLinks) ByID(
	ctx context.Context, linkID identifier.ID, code locale.Code,
) (PublicExternalLink, bool, error) {
	canonical, _ := locale.Parse(string(code))
	if canonical == "" || !linkID.IsV7() {
		var absent PublicExternalLink

		return absent, false, nil
	}

	link, found, err := service.store.FindPublicExternalLink(ctx, linkID, canonical)
	if err != nil {
		return PublicExternalLink{}, false, fmt.Errorf("find public external link: %w", err)
	}

	return link, found, nil
}
