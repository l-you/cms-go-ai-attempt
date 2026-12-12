package s3

import (
	"context"
	"io"
	"net/http"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/media"
)

const uploadObjectTimeout = 30 * time.Second

// UploadObjectReader opens the accepted generation for worker-side verification.
type UploadObjectReader struct {
	scope  *UploadSigner
	client *http.Client
}

// NewUploadObjectReader binds the worker to one temporary object bucket.
func NewUploadObjectReader(
	endpoint, bucket, region string, credentials aws.CredentialsProvider,
) (*UploadObjectReader, error) {
	scope, err := NewUploadSigner(endpoint, bucket, region, credentials)
	if err != nil {
		return nil, err
	}

	return &UploadObjectReader{scope: scope, client: uploadReadClient(uploadObjectTimeout)}, nil
}

// OpenMediaUpload returns a bounded object body the caller must close.
func (reader *UploadObjectReader) OpenMediaUpload(
	ctx context.Context, upload identifier.ID, observed application.MediaUploadObservation,
) (io.ReadCloser, error) {
	if reader == nil || reader.scope == nil || ctx == nil {
		return nil, application.ErrMediaUploadFinalizeUnavailable
	}

	key, err := media.TemporaryUploadKey(upload)
	if err != nil {
		return nil, application.ErrInvalidMediaUploadIntent
	}

	if !validUploadHead(observed, nil) || observed.Version == "null" {
		return nil, application.ErrMediaUploadObjectMismatch
	}

	request, err := reader.newRequest(ctx, key, observed)
	if err != nil {
		return nil, err
	}

	response, err := reader.client.Do(request)
	if err != nil {
		return nil, application.ErrMediaUploadFinalizeUnavailable
	}

	err = validateUploadObjectResponse(response, observed)
	if err != nil {
		_ = response.Body.Close()

		return nil, err
	}

	return response.Body, nil
}

func (reader *UploadObjectReader) newRequest(
	ctx context.Context, key string, observed application.MediaUploadObservation,
) (*http.Request, error) {
	request, err := reader.scope.newUploadReadRequest(ctx, http.MethodGet, key)
	if err != nil {
		return nil, err
	}

	request.Header.Set("If-Match", observed.ETag)
	request.Header.Set("Accept-Encoding", "identity")

	if observed.Version != "" {
		query := request.URL.Query()
		query.Set("versionId", observed.Version)
		request.URL.RawQuery = query.Encode()
	}

	return request, reader.scope.signUploadRead(ctx, request)
}

func validateUploadObjectResponse(response *http.Response, observed application.MediaUploadObservation) error {
	switch response.StatusCode {
	case http.StatusOK:
		current, err := decodeUploadHead(response)
		if err != nil || response.Uncompressed || response.Header.Get("Content-Range") != "" ||
			!matchesUploadObservation(current, observed) {
			return application.ErrMediaUploadObjectMismatch
		}

		return nil
	case http.StatusNotFound:
		return application.ErrMediaUploadObjectMissing
	case http.StatusPreconditionFailed:
		return application.ErrMediaUploadObjectMismatch
	default:
		return application.ErrMediaUploadFinalizeUnavailable
	}
}

func matchesUploadObservation(current, observed application.MediaUploadObservation) bool {
	return current.ByteLength == observed.ByteLength && current.ContentType == observed.ContentType &&
		current.ETag == observed.ETag && current.Version == observed.Version &&
		(!observed.HasChecksum || (current.HasChecksum && current.Checksum == observed.Checksum))
}
