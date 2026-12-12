package graphql

import (
	"context"
	"errors"
	"fmt"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/transport/graphql/model"
)

func (query *queryResolver) PublicMedia(
	ctx context.Context, input model.PublicMediaInput,
) (*model.PublicMedia, error) {
	if query.media == nil {
		return nil, internalFaultError{}
	}

	mediaID, _ := identifier.FromBytes(input.ID)

	medium, found, err := query.media.ByID(ctx, mediaID, coreLocale(input.Locale))
	if err != nil && !errors.Is(err, application.ErrInvalidPublicMediaSelector) {
		return nil, fmt.Errorf("find public media: %w", err)
	}

	if !found {
		var absent *model.PublicMedia

		return absent, nil
	}

	description, caption := wireOptionalMediaText(medium.Text)
	result := &model.PublicMedia{
		ID: medium.ID.Bytes(), Locale: input.Locale, Alt: medium.Text.Alt(), Description: description, Caption: caption,
		ContentType: medium.MIME, ByteLength: int(medium.ByteLength), Width: int(medium.Width), Height: int(medium.Height),
	}

	return result, nil
}
