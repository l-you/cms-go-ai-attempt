package graphql

import (
	"context"
	"errors"
	"fmt"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/transport/graphql/model"
)

func (mutation *mutationResolver) DeleteMedia(
	ctx context.Context, input model.DeleteMediaInput,
) (model.DeleteMediaResult, error) {
	if mutation.mediaDelete == nil {
		return nil, internalFaultError{}
	}

	command, _ := identifier.FromBytes(input.CommandID)
	medium, _ := identifier.FromBytes(input.MediaID)

	receipt, err := mutation.mediaDelete.Delete(ctx, currentAuthorization(ctx), command, medium)

	switch {
	case err == nil:
		return &model.MediaDeleted{MediaID: receipt.MediaID.Bytes(), DeletedAt: receipt.DeletedAt}, nil
	case errors.Is(err, application.ErrCommandConflict):
		return &model.CommandConflict{Code: model.CommandConflictCodeCommandConflict}, nil
	}

	if code := mediaDeleteRejection(err); code != "" {
		return &model.MediaDeleteRejected{Code: code}, nil
	}

	return nil, fmt.Errorf("delete media: %w", err)
}

func mediaDeleteRejection(err error) model.MediaDeleteRejectionCode {
	switch {
	case errors.Is(err, application.ErrInvalidMediaDelete):
		return model.MediaDeleteRejectionCodeInvalidInput
	case errors.Is(err, application.ErrUnauthenticated):
		return model.MediaDeleteRejectionCodeUnauthenticated
	case errors.Is(err, application.ErrForbidden):
		return model.MediaDeleteRejectionCodeForbidden
	case errors.Is(err, application.ErrMediaDeleteNotFound):
		return model.MediaDeleteRejectionCodeMediaNotFound
	case errors.Is(err, application.ErrMediaDeleteReferenced):
		return model.MediaDeleteRejectionCodeMediaReferenced
	default:
		return ""
	}
}
