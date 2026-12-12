package s3

import (
	"context"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/media"
)

var (
	// ErrBlobStorageMismatch identifies an occupied key with incompatible object metadata.
	ErrBlobStorageMismatch = errors.New("stored blob does not match verified payload")
	// ErrBlobStorageUnavailable redacts provider failures and unavailable blob storage.
	ErrBlobStorageUnavailable = errors.New("verified blob storage unavailable")
)

// BlobWriter publishes verified bytes into the configured final bucket.
type BlobWriter struct {
	scope  *UploadSigner
	client *http.Client
}

// NewBlobWriter binds one final bucket and its worker credentials.
func NewBlobWriter(endpoint, bucket, region string, credentials aws.CredentialsProvider) (*BlobWriter, error) {
	scope, err := NewUploadSigner(endpoint, bucket, region, credentials)
	if err != nil {
		return nil, err
	}

	return &BlobWriter{scope: scope, client: uploadReadClient(uploadObjectTimeout)}, nil
}

// PutVerifiedBlob streams staged bytes without replacing an existing object.
// The caller owns and positions the staged reader and retains its close responsibility.
func (writer *BlobWriter) PutVerifiedBlob(
	ctx context.Context, staged io.Reader, blob media.BlobIdentity, mime string,
) (application.MediaUploadObservation, error) {
	if writer == nil || writer.scope == nil || ctx == nil || staged == nil {
		return application.MediaUploadObservation{}, ErrBlobStorageUnavailable
	}

	key := blob.Key()

	request, err := writer.newBlobPUT(ctx, staged, blob, key, mime)
	if err != nil {
		return application.MediaUploadObservation{}, err
	}

	response, err := writer.client.Do(request)
	if err != nil {
		return application.MediaUploadObservation{}, ErrBlobStorageUnavailable
	}

	_ = response.Body.Close()

	switch response.StatusCode {
	case http.StatusOK, http.StatusPreconditionFailed:
		return writer.confirmStoredBlob(ctx, blob, key, mime)
	default:
		return application.MediaUploadObservation{}, ErrBlobStorageUnavailable
	}
}

func (writer *BlobWriter) newBlobPUT(
	ctx context.Context, staged io.Reader, blob media.BlobIdentity, key, mime string,
) (*http.Request, error) {
	if key == "" || !strings.HasPrefix(mime, "image/") || len(mime) > media.MaxUploadMIMEBytes {
		return nil, ErrBlobStorageMismatch
	}

	target := writer.scope.endpoint
	target.Path = "/" + writer.scope.bucket + "/" + key

	request, err := http.NewRequestWithContext(ctx, http.MethodPut, target.String(), io.NopCloser(staged))
	if err != nil {
		return nil, ErrBlobStorageUnavailable
	}

	digest := blob.SHA256()

	request.ContentLength = blob.ByteLength()
	request.Header.Set("Content-Type", mime)
	request.Header.Set("If-None-Match", "*")
	request.Header.Set(checksumHeader, base64.StdEncoding.EncodeToString(digest[:]))

	err = writer.scope.signObjectRequest(ctx, request, hex.EncodeToString(digest[:]))
	if err != nil {
		return nil, ErrBlobStorageUnavailable
	}

	return request, nil
}

func (writer *BlobWriter) confirmStoredBlob(
	ctx context.Context, blob media.BlobIdentity, key, mime string,
) (application.MediaUploadObservation, error) {
	request, err := writer.scope.newUploadReadRequest(ctx, http.MethodHead, key)
	if err != nil {
		return application.MediaUploadObservation{}, ErrBlobStorageUnavailable
	}

	err = writer.scope.signUploadRead(ctx, request)
	if err != nil {
		return application.MediaUploadObservation{}, ErrBlobStorageUnavailable
	}

	response, err := writer.client.Do(request)
	if err != nil {
		return application.MediaUploadObservation{}, ErrBlobStorageUnavailable
	}

	defer func() { _ = response.Body.Close() }()

	if response.StatusCode != http.StatusOK {
		return application.MediaUploadObservation{}, ErrBlobStorageUnavailable
	}

	stored, err := decodeUploadHead(response)
	if err != nil || !stored.HasChecksum || stored.Checksum != blob.SHA256() ||
		stored.ByteLength != blob.ByteLength() || stored.ContentType != mime {
		return application.MediaUploadObservation{}, ErrBlobStorageMismatch
	}

	return stored, nil
}
