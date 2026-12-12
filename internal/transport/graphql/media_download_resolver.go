package graphql

import (
	"context"
	"fmt"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/transport/graphql/model"
)

func (query *queryResolver) MediaDownload(
	ctx context.Context, selector model.MediaDownloadSelector,
) (*model.MediaDownloadGrant, error) {
	if query.mediaDownload == nil {
		return nil, application.ErrMediaDownloadUnavailable
	}

	mediaID, _ := identifier.FromBytes(selector.ID)

	grant, found, err := query.mediaDownload.ByID(ctx, mediaID)
	if err != nil {
		return nil, fmt.Errorf("grant media download: %w", err)
	}

	if !found {
		var absent *model.MediaDownloadGrant

		return absent, nil
	}

	return &model.MediaDownloadGrant{URL: grant.URL(), ExpiresAt: grant.ExpiresAt}, nil
}
