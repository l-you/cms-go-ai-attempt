package application

import (
	"context"
	"fmt"
	"time"

	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

// PublicPost is a published rendering snapshot.
type PublicPost struct {
	ID               identifier.ID
	Slug             string
	Title            string
	Markdown         string
	Kind             content.PostKind
	FirstPublishedAt time.Time
	SEOTitle         *string
	SEODescription   *string
	SEOMedia         identifier.ID
	Attachment       identifier.ID
}

// PublicPostRoute contains either one public snapshot or a canonical redirect slug.
type PublicPostRoute struct {
	Post         *PublicPost
	RedirectSlug string
}

// PublicPostStore looks up routes in one enabled locale using published pointers.
type PublicPostStore interface {
	FindPublicPostRoute(ctx context.Context, slug string, code locale.Code) (PublicPostRoute, bool, error)
}

// PublicPosts serves published post routes.
type PublicPosts struct{ store PublicPostStore }

// NewPublicPosts composes a public post lookup with its storage port.
func NewPublicPosts(store PublicPostStore) *PublicPosts { return &PublicPosts{store: store} }

// BySlug returns one exact route or an absent result.
func (service *PublicPosts) BySlug(
	ctx context.Context, slug string, code locale.Code,
) (PublicPostRoute, bool, error) {
	normalized, _ := content.NormalizeAuthorSlug(slug)

	canonical, _ := locale.Parse(string(code))
	if normalized == "" || normalized != slug || canonical == "" {
		var absent PublicPostRoute

		return absent, false, nil
	}

	route, found, err := service.store.FindPublicPostRoute(ctx, normalized, canonical)
	if err != nil {
		return PublicPostRoute{}, false, fmt.Errorf("find public post route: %w", err)
	}

	return route, found, nil
}
