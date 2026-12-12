package graphql

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/transport/graphql/model"
)

func (query *queryResolver) MediaUploadStatus(
	ctx context.Context, uploadID uuid.UUID,
) (*model.MediaUploadStatus, error) {
	if query.uploadStatus == nil {
		return nil, internalFaultError{}
	}

	upload, _ := identifier.FromBytes(uploadID)

	status, found, err := query.uploadStatus.Read(ctx, currentAuthorization(ctx), upload)
	if err != nil {
		return nil, fmt.Errorf("read media upload status: %w", err)
	}

	if !found {
		var absent *model.MediaUploadStatus

		return absent, nil
	}

	phase, err := wireUploadPhase(status.State)
	if err != nil {
		return nil, err
	}

	return &model.MediaUploadStatus{
		UploadID: status.UploadID.Bytes(), State: phase, ExpiresAt: status.ExpiresAt,
		JobID: optionalUploadStatusID(status.JobID), MediaID: optionalUploadStatusID(status.MediaID),
	}, nil
}

func optionalUploadStatusID(id identifier.ID) *uuid.UUID {
	if !id.Valid() {
		return nil
	}

	value := uuid.UUID(id.Bytes())

	return &value
}

func wireUploadPhase(phase application.MediaUploadPhase) (model.MediaUploadPhase, error) {
	switch phase {
	case application.MediaWaitingForUpload:
		return model.MediaUploadPhaseWaitingForUpload, nil
	case application.MediaVerifying:
		return model.MediaUploadPhaseVerifying, nil
	case application.MediaReady:
		return model.MediaUploadPhaseReady, nil
	case application.MediaFailed:
		return model.MediaUploadPhaseFailed, nil
	case application.MediaExpired:
		return model.MediaUploadPhaseExpired, nil
	default:
		return "", internalFaultError{}
	}
}
