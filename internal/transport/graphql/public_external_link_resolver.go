package graphql

import (
	"context"
	"fmt"

	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/transport/graphql/model"
)

func (query *queryResolver) PublicExternalLink(
	ctx context.Context, selector model.PublicExternalLinkSelector,
) (*model.PublicExternalLink, error) {
	if query.links == nil {
		return nil, internalFaultError{}
	}

	linkID, _ := identifier.FromBytes(selector.ID)

	link, found, err := query.links.ByID(ctx, linkID, coreLocale(selector.Locale))
	if err != nil {
		return nil, fmt.Errorf("read public external link: %w", err)
	}

	if !found {
		var absent *model.PublicExternalLink

		return absent, nil
	}

	return &model.PublicExternalLink{
		ID: link.ID.Bytes(), TargetURL: link.Target.String(), Locale: selector.Locale, Title: link.Translation.Title(),
	}, nil
}
