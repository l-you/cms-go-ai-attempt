package graphql

import (
	"context"
	"fmt"
	"strconv"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/transport/graphql/model"
)

func (query *queryResolver) AdminExternalLink(
	ctx context.Context, selector model.AdminExternalLinkSelector,
) (*model.AdminExternalLink, error) {
	if query.adminLinks == nil {
		return nil, internalFaultError{}
	}

	linkID, _ := identifier.FromBytes(selector.ID)

	link, found, err := query.adminLinks.ByID(ctx, currentAuthorization(ctx), linkID, coreLocale(selector.Locale))
	if err != nil {
		return nil, fmt.Errorf("read editorial external link: %w", err)
	}

	if !found {
		var absent *model.AdminExternalLink

		return absent, nil
	}

	result := &model.AdminExternalLink{
		ID: link.ID.Bytes(), TargetURL: link.Target.String(), Retired: link.Retired,
		Head: wireExternalLinkHead(link.Head), Translation: nil,
	}
	if translation := link.Translation; translation != nil {
		result.Translation = &model.AdminExternalLinkTranslation{
			Locale: selector.Locale, Title: translation.Text.Title(), Head: wireExternalLinkHead(translation.Head),
		}
	}

	return result, nil
}

func wireExternalLinkHead(head application.MetadataHead) *model.ExternalLinkHead {
	return &model.ExternalLinkHead{RevisionID: head.RevisionID.Bytes(), Version: strconv.FormatInt(head.Version, 10)}
}
