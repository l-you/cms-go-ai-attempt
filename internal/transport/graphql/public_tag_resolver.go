package graphql

import (
	"context"
	"errors"
	"fmt"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/transport/graphql/model"
)

func (query *queryResolver) PublicTagByIdentifier(
	ctx context.Context, identifier string, locale model.Locale,
) (*model.PublicTag, error) {
	if query.tags == nil {
		return nil, internalFaultError{}
	}

	tag, found, err := query.tags.ByIdentifier(ctx, identifier, coreLocale(locale))
	if err != nil && !errors.Is(err, application.ErrInvalidPublicTagSelector) {
		return nil, fmt.Errorf("read public tag: %w", err)
	}

	if !found {
		var absent *model.PublicTag

		return absent, nil
	}

	return &model.PublicTag{
		ID: tag.ID.Bytes(), Identifier: tag.Identifier.String(), Locale: locale, Title: tag.Translation.Title(),
	}, nil
}
