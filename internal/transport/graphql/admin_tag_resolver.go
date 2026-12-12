package graphql

import (
	"context"
	"fmt"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/transport/graphql/model"
)

func (query *queryResolver) AdminTag(ctx context.Context, selector model.AdminTagSelector) (*model.AdminTag, error) {
	if query.adminTags == nil {
		return nil, internalFaultError{}
	}

	tagID, _ := identifier.FromBytes(selector.ID)

	tag, found, err := query.adminTags.ByID(ctx, currentAuthorization(ctx), tagID, coreLocale(selector.Locale))
	if err != nil {
		return nil, fmt.Errorf("read editorial tag: %w", err)
	}

	if !found {
		var absent *model.AdminTag

		return absent, nil
	}

	return wireAdminTag(tag, selector.Locale), nil
}

func wireAdminTag(tag application.AdminTag, locale model.Locale) *model.AdminTag {
	result := &model.AdminTag{
		ID: tag.ID.Bytes(), Identifier: tag.Identifier.String(), Retired: tag.Retired,
		Head: wireTagHead(tag.Head), Translation: nil,
	}
	if translation := tag.Translation; translation != nil {
		result.Translation = &model.AdminTagTranslation{
			Locale: locale, Title: translation.Text.Title(), Head: wireTagHead(translation.Head),
		}
	}

	return result
}
