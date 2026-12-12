package s3

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/media"
)

// ErrDownloadSigningUnavailable redacts signing, credential and invalid-request failures.
var ErrDownloadSigningUnavailable = errors.New("media download signing unavailable")

// BlobDownloadSigner grants GET access without reading or proxying object bytes.
type BlobDownloadSigner struct{ scope *UploadSigner }

// NewBlobDownloadSigner binds the final bucket and a read-only signing identity.
func NewBlobDownloadSigner(
	endpoint, bucket, region string, credentials aws.CredentialsProvider,
) (*BlobDownloadSigner, error) {
	scope, err := NewUploadSigner(endpoint, bucket, region, credentials)
	if err != nil {
		return nil, err
	}

	return &BlobDownloadSigner{scope: scope}, nil
}

// SignMediaDownloadGET binds one blob and clamps validity to the credential deadline.
func (adapter *BlobDownloadSigner) SignMediaDownloadGET(
	ctx context.Context, blob media.BlobIdentity, now time.Time,
) (application.MediaDownloadGET, error) {
	if adapter == nil || adapter.scope == nil || ctx == nil || ctx.Err() != nil || blob.Key() == "" || now.IsZero() {
		return application.MediaDownloadGET{}, ErrDownloadSigningUnavailable
	}

	credentials, err := adapter.scope.credentials.Retrieve(ctx)
	if err != nil || !credentials.HasKeys() {
		return application.MediaDownloadGET{}, ErrDownloadSigningUnavailable
	}

	issued := now.UTC().Truncate(time.Second)

	expires := uploadSigningDeadline(issued.Add(application.MediaDownloadLifetime), credentials)
	if !expires.After(now) {
		return application.MediaDownloadGET{}, ErrDownloadSigningUnavailable
	}

	return adapter.signGET(ctx, blob, credentials, issued, expires)
}

func (adapter *BlobDownloadSigner) signGET(
	ctx context.Context, blob media.BlobIdentity, credentials aws.Credentials, issued, expires time.Time,
) (application.MediaDownloadGET, error) {
	target := adapter.scope.endpoint
	target.Path = "/" + adapter.scope.bucket + "/" + blob.Key()
	query := make(url.Values)
	query.Set("X-Amz-Expires", strconv.FormatInt(int64(expires.Sub(issued)/time.Second), 10))
	query.Set("response-cache-control", "private, no-store")
	target.RawQuery = query.Encode()

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, target.String(), http.NoBody)
	if err != nil {
		return application.MediaDownloadGET{}, ErrDownloadSigningUnavailable
	}

	signed, _, err := adapter.scope.signer.PresignHTTP(
		ctx, credentials, request, "UNSIGNED-PAYLOAD", "s3", adapter.scope.region, issued)
	if err != nil {
		return application.MediaDownloadGET{}, ErrDownloadSigningUnavailable
	}

	return application.NewMediaDownloadGET(signed, expires), nil
}
