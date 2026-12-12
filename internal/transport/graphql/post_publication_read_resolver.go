package graphql

import (
	"context"
	"fmt"

	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/transport/graphql/model"
)

func (query *queryResolver) AdminPostPublication(
	ctx context.Context, selector model.AdminPostPublicationSelector,
) (*model.AdminPostPublication, error) {
	if query.postEditor == nil {
		return nil, internalFaultError{}
	}

	parsed, _ := identifier.FromBytes(selector.PostID)

	publication, found, err := query.postEditor.Publication(ctx, currentAuthorization(ctx), parsed)
	if err != nil {
		return nil, fmt.Errorf("read publication snapshot: %w", err)
	}

	if !found {
		var absent *model.AdminPostPublication

		return absent, nil
	}

	locales := make([]model.AdminPostPublicationLocale, 0, len(publication.Locales))

	for _, current := range publication.Locales {
		code, err := wireLocale(current.Head.Locale)
		if err != nil {
			return nil, err
		}

		locales = append(locales, model.AdminPostPublicationLocale{
			Locale: code, LocaleRevisionID: current.Head.RevisionID.Bytes(), Enabled: current.Enabled,
		})
	}

	return &model.AdminPostPublication{
		PostID: selector.PostID, SharedRevisionID: publication.SharedRevisionID.Bytes(), Locales: locales,
	}, nil
}
