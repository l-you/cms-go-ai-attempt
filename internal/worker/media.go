package worker

import (
	"context"
	"crypto/sha256"
	"fmt"
	"image"
	"io"
	"os"

	"github.com/RevoTale/cms-go/internal/adapters/raster"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/media"
)

type mediaObjectReader interface {
	OpenMediaUpload(
		ctx context.Context, upload identifier.ID, observed application.MediaUploadObservation,
	) (io.ReadCloser, error)
}

type mediaBlobWriter interface {
	PutVerifiedBlob(
		ctx context.Context, staged io.Reader, blob media.BlobIdentity, mime string,
	) (application.MediaUploadObservation, error)
}

// VerifiedUpload describes persisted blob bytes ready for database registration.
type VerifiedUpload struct {
	Blob       media.BlobIdentity
	Dimensions image.Point
	Stored     application.MediaUploadObservation
}

// StoreVerifiedUpload validates and stores the accepted object bytes without a database transaction.
func StoreVerifiedUpload(
	ctx context.Context, source mediaObjectReader, blobs mediaBlobWriter,
	upload identifier.ID, observed application.MediaUploadObservation,
) (VerifiedUpload, error) {
	staged, err := os.CreateTemp("", "cms-verified-media-*")
	if err != nil {
		return VerifiedUpload{}, media.ErrPayloadTransfer
	}

	defer func() {
		_ = staged.Close()
		_ = os.Remove(staged.Name())
	}()

	checked, err := verifyStagedUpload(ctx, source, staged, upload, observed)
	if err != nil {
		return VerifiedUpload{}, err
	}

	_, err = staged.Seek(0, io.SeekStart)
	if err != nil {
		return VerifiedUpload{}, media.ErrPayloadTransfer
	}

	checked.Stored, err = blobs.PutVerifiedBlob(ctx, staged, checked.Blob, observed.ContentType)
	if err != nil {
		return VerifiedUpload{}, fmt.Errorf("store verified blob: %w", err)
	}

	return checked, nil
}

func verifyStagedUpload(
	ctx context.Context, source mediaObjectReader, staged *os.File,
	upload identifier.ID, observed application.MediaUploadObservation,
) (VerifiedUpload, error) {
	body, err := source.OpenMediaUpload(ctx, upload, observed)
	if err != nil {
		return VerifiedUpload{}, fmt.Errorf("open accepted upload: %w", err)
	}

	var expected *[sha256.Size]byte

	if observed.HasChecksum {
		expected = &observed.Checksum
	}

	digest, err := media.StagePayload(body, staged, observed.ByteLength, expected)
	closeErr := body.Close()

	if err != nil {
		return VerifiedUpload{}, fmt.Errorf("stage accepted upload: %w", err)
	}

	if closeErr != nil {
		return VerifiedUpload{}, media.ErrPayloadTransfer
	}

	dimensions, err := raster.Validate(staged, observed.ContentType)
	if err != nil {
		return VerifiedUpload{}, fmt.Errorf("decode staged upload: %w", err)
	}

	blob, err := media.NewBlobIdentity(digest, observed.ByteLength)
	if err != nil {
		return VerifiedUpload{}, fmt.Errorf("identify verified blob: %w", err)
	}

	var observedBlob application.MediaUploadObservation

	return VerifiedUpload{Blob: blob, Dimensions: dimensions, Stored: observedBlob}, nil
}
