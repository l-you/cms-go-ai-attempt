package graphql

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/media"
	"github.com/RevoTale/cms-go/internal/transport/graphql/model"
)

// MediaUploadServices contains the optional, independently authorized media endpoints.
type MediaUploadServices struct {
	Create   *application.MediaUploadService
	Finalize *application.MediaUploadFinalizeService
}

func (mutation *mutationResolver) CreateMediaUpload(
	ctx context.Context, input model.CreateMediaUploadInput,
) (model.CreateMediaUploadResult, error) {
	command, _ := identifier.FromBytes(input.CommandID)
	metadata, valid := parseMediaMetadata(input)

	if !command.Valid() || !valid {
		return mediaUploadRejected(model.MediaUploadRejectionCodeInvalidInput), nil
	}

	if mutation.mediaUploads.Create == nil {
		return mediaUploadRejected(model.MediaUploadRejectionCodeUnavailable), nil
	}

	grant, err := mutation.mediaUploads.Create.Create(ctx, currentAuthorization(ctx), command, metadata)
	if err == nil {
		return wireMediaUploadCreated(grant), nil
	}

	if errors.Is(err, application.ErrCommandConflict) {
		return &model.CommandConflict{Code: model.CommandConflictCodeCommandConflict}, nil
	}

	if code := mediaUploadRejection(err); code != "" {
		return mediaUploadRejected(code), nil
	}

	return nil, fmt.Errorf("create media upload: %w", err)
}

func (mutation *mutationResolver) FinalizeMediaUpload(
	ctx context.Context, input model.FinalizeMediaUploadInput,
) (model.FinalizeMediaUploadResult, error) {
	command, _ := identifier.FromBytes(input.CommandID)
	if !command.Valid() {
		return mediaUploadRejected(model.MediaUploadRejectionCodeInvalidInput), nil
	}

	if mutation.mediaUploads.Finalize == nil {
		return mediaUploadRejected(model.MediaUploadRejectionCodeUnavailable), nil
	}

	receipt, err := mutation.mediaUploads.Finalize.Finalize(ctx, currentAuthorization(ctx), command)
	if err == nil {
		return &model.MediaUploadFinalized{UploadID: receipt.UploadID.Bytes(), JobID: receipt.JobID.Bytes()}, nil
	}

	if code := mediaUploadRejection(err); code != "" {
		return mediaUploadRejected(code), nil
	}

	return nil, fmt.Errorf("finalize media upload: %w", err)
}

func parseMediaMetadata(input model.CreateMediaUploadInput) (media.UploadMetadata, bool) {
	var checksum []byte

	if encoded := input.ChecksumSha256; encoded != nil {
		if len(*encoded) != base64.StdEncoding.EncodedLen(sha256.Size) {
			return media.UploadMetadata{}, false
		}

		decoded, err := base64.StdEncoding.Strict().DecodeString(*encoded)
		if err != nil || len(decoded) != sha256.Size {
			return media.UploadMetadata{}, false
		}

		checksum = decoded
	}

	result, err := media.NewUploadMetadata(input.Filename, input.ContentType, int64(input.ByteLength), checksum)
	if err != nil {
		return media.UploadMetadata{}, false
	}

	return attachMediaInitialText(result, input.InitialText)
}

func attachMediaInitialText(
	metadata media.UploadMetadata, input *model.MediaUploadInitialTextInput,
) (media.UploadMetadata, bool) {
	if input == nil {
		return media.UploadMetadata{}, false
	}

	text, err := media.NewLocalizedText(input.Alt, input.Description, input.Caption)
	if err != nil {
		return media.UploadMetadata{}, false
	}

	result, err := metadata.WithInitialText(coreLocale(input.Locale), text)

	return result, err == nil
}

func wireMediaUploadCreated(grant application.MediaUploadGrant) *model.MediaUploadCreated {
	result := &model.MediaUploadCreated{
		UploadID: grant.UploadID.Bytes(), PutURL: grant.PUT.URL(), ContentType: grant.PUT.ContentType,
		ChecksumSha256: nil, ExpiresAt: grant.PUT.ExpiresAt,
	}
	if grant.PUT.ChecksumSHA256 != "" {
		result.ChecksumSha256 = &grant.PUT.ChecksumSHA256
	}

	return result
}

func mediaUploadRejected(code model.MediaUploadRejectionCode) *model.MediaUploadRejected {
	return &model.MediaUploadRejected{Code: code}
}

func mediaUploadRejection(err error) model.MediaUploadRejectionCode {
	switch {
	case errors.Is(err, application.ErrUnauthenticated):
		return model.MediaUploadRejectionCodeUnauthenticated
	case errors.Is(err, application.ErrForbidden):
		return model.MediaUploadRejectionCodeForbidden
	case errors.Is(err, application.ErrInvalidMediaUploadIntent):
		return model.MediaUploadRejectionCodeInvalidInput
	case errors.Is(err, application.ErrMediaUploadNotFound):
		return model.MediaUploadRejectionCodeScopeNotFound
	case errors.Is(err, application.ErrMediaUploadExpired):
		return model.MediaUploadRejectionCodeExpired
	case errors.Is(err, application.ErrMediaUploadObjectMissing):
		return model.MediaUploadRejectionCodeObjectMissing
	case errors.Is(err, application.ErrMediaUploadObjectMismatch):
		return model.MediaUploadRejectionCodeObjectMismatch
	default:
		return ""
	}
}
