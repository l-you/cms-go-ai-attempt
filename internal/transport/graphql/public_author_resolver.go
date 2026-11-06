package graphql

import (
	"context"
	"errors"
	"fmt"

	"github.com/RevoTale/cms-go/internal/application"

	"github.com/RevoTale/cms-go/internal/transport/graphql/model"
)

func (query *queryResolver) PublicAuthorBySlug(
	ctx context.Context, slug string, locale model.Locale,
) (*model.PublicAuthor, error) {
	if query.authors == nil {
		return nil, internalFaultError{}
	}

	author, found, err := query.authors.BySlug(ctx, slug, coreLocale(locale))
	if err != nil && !errors.Is(err, application.ErrInvalidPublicAuthorSelector) {
		return nil, fmt.Errorf("read public author: %w", err)
	}

	if !found {
		var absent *model.PublicAuthor

		return absent, nil
	}

	result := &model.PublicAuthor{
		ID: author.ID.Bytes(), Slug: author.Slug, Locale: locale,
		Name: author.Translation.Name(), Bio: nil, Avatar: nil,
	}
	bio, hasBio := author.Translation.Bio()

	if hasBio {
		result.Bio = &bio
	}

	if author.AvatarID.IsV7() {
		result.Avatar = &model.PublicAuthorAvatar{ID: author.AvatarID.Bytes()}
	}

	return result, nil
}
