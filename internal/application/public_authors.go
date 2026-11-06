package application

import (
	"context"
	"errors"
	"fmt"

	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

// PublicAuthor contains only the fields needed to present one author's localized profile.
type PublicAuthor struct {
	ID          identifier.ID
	Slug        string
	AvatarID    identifier.ID
	Translation content.AuthorTranslation
}

// PublicAuthorStore returns one live author and its exact enabled locale in a single snapshot.
type PublicAuthorStore interface {
	FindPublicAuthor(ctx context.Context, slug string, code locale.Code) (PublicAuthor, bool, error)
}

// ErrInvalidPublicAuthorSelector identifies a slug or locale outside the public lookup contract.
var ErrInvalidPublicAuthorSelector = errors.New("invalid public author selector")

// PublicAuthors owns the author lookup contract used by public delivery.
type PublicAuthors struct{ store PublicAuthorStore }

// NewPublicAuthors composes public author delivery with its bounded lookup port.
func NewPublicAuthors(store PublicAuthorStore) *PublicAuthors {
	return &PublicAuthors{store: store}
}

// BySlug validates selectors and distinguishes a missing public author translation from a failure.
func (service *PublicAuthors) BySlug(ctx context.Context, slug string, code locale.Code) (PublicAuthor, bool, error) {
	normalized, err := content.NormalizeAuthorSlug(slug)
	if err != nil {
		return PublicAuthor{}, false, errors.Join(ErrInvalidPublicAuthorSelector, err)
	}

	_, err = locale.Parse(string(code))
	if err != nil {
		return PublicAuthor{}, false, errors.Join(ErrInvalidPublicAuthorSelector, err)
	}

	author, found, err := service.store.FindPublicAuthor(ctx, normalized, code)
	if err != nil {
		return PublicAuthor{}, false, fmt.Errorf("find public author: %w", err)
	}

	return author, found, nil
}
