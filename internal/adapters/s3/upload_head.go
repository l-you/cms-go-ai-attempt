package s3

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"net/http"
	"regexp"
	"time"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/media"
	"github.com/aws/aws-sdk-go-v2/aws"
)

const (
	uploadHeadTimeout     = 5 * time.Second
	maxUploadETagBytes    = 256
	maxUploadVersionBytes = 1024
)

var (
	uploadETagShape    = regexp.MustCompile(`^"[!#-~]+"$`)
	uploadVersionShape = regexp.MustCompile(`^[!-~]+$`)
)

// UploadHeadReader performs bounded metadata requests to a configured storage origin.
type UploadHeadReader struct {
	scope  *UploadSigner
	client *http.Client
}

// NewUploadHeadReader binds an independent storage credential provider for HEAD.
func NewUploadHeadReader(
	endpoint, bucket, region string, credentials aws.CredentialsProvider,
) (*UploadHeadReader, error) {
	scope, err := NewUploadSigner(endpoint, bucket, region, credentials)
	if err != nil {
		return nil, err
	}

	return &UploadHeadReader{
		scope: scope, client: uploadReadClient(uploadHeadTimeout),
	}, nil
}

// ReadMediaUploadHead reads the metadata of the current temporary object without transferring its body.
func (reader *UploadHeadReader) ReadMediaUploadHead(
	ctx context.Context, upload identifier.ID,
) (application.MediaUploadObservation, error) {
	if reader == nil || reader.scope == nil || ctx == nil {
		return application.MediaUploadObservation{}, application.ErrMediaUploadFinalizeUnavailable
	}

	key, err := media.TemporaryUploadKey(upload)
	if err != nil {
		return application.MediaUploadObservation{}, application.ErrInvalidMediaUploadIntent
	}

	request, err := reader.newRequest(ctx, key)
	if err != nil {
		return application.MediaUploadObservation{}, err
	}

	response, err := reader.client.Do(request)
	if err != nil {
		return application.MediaUploadObservation{}, application.ErrMediaUploadFinalizeUnavailable
	}

	defer func() { _ = response.Body.Close() }()

	switch response.StatusCode {
	case http.StatusOK:
		return decodeUploadHead(response)
	case http.StatusNotFound:
		return application.MediaUploadObservation{}, application.ErrMediaUploadObjectMissing
	default:
		return application.MediaUploadObservation{}, application.ErrMediaUploadFinalizeUnavailable
	}
}

func (reader *UploadHeadReader) newRequest(ctx context.Context, key string) (*http.Request, error) {
	request, err := reader.scope.newUploadReadRequest(ctx, http.MethodHead, key)
	if err != nil {
		return nil, err
	}

	return request, reader.scope.signUploadRead(ctx, request)
}

func uploadReadClient(timeout time.Duration) *http.Client {
	return &http.Client{
		Transport: nil, Jar: nil, Timeout: timeout,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}

func (scope *UploadSigner) newUploadReadRequest(ctx context.Context, method, key string) (*http.Request, error) {
	target := scope.endpoint
	target.Path = "/" + scope.bucket + "/" + key

	request, err := http.NewRequestWithContext(ctx, method, target.String(), http.NoBody)
	if err != nil {
		return nil, application.ErrMediaUploadFinalizeUnavailable
	}

	request.Header.Set("X-Amz-Checksum-Mode", "ENABLED")

	return request, nil
}

func (scope *UploadSigner) signUploadRead(ctx context.Context, request *http.Request) error {
	digest := sha256.Sum256(nil)

	return scope.signObjectRequest(ctx, request, hex.EncodeToString(digest[:]))
}

func (scope *UploadSigner) signObjectRequest(ctx context.Context, request *http.Request, hash string) error {
	credentials, err := scope.credentials.Retrieve(ctx)
	if err != nil || !credentials.HasKeys() {
		return application.ErrMediaUploadFinalizeUnavailable
	}

	request.Header.Set("X-Amz-Content-Sha256", hash)

	err = scope.signer.SignHTTP(ctx, credentials, request, hash, "s3", scope.region, time.Now())
	if err != nil {
		return application.ErrMediaUploadFinalizeUnavailable
	}

	return nil
}

func decodeUploadHead(response *http.Response) (application.MediaUploadObservation, error) {
	var observed application.MediaUploadObservation

	observed.ByteLength = response.ContentLength
	observed.ContentType = response.Header.Get("Content-Type")
	observed.ETag = response.Header.Get("ETag")
	observed.Version = response.Header.Get("X-Amz-Version-Id")

	if observed.Version == "null" {
		observed.Version = ""
	}

	if !validUploadHead(observed, response.Header) {
		return application.MediaUploadObservation{}, application.ErrMediaUploadObjectMismatch
	}

	raw := response.Header.Get(checksumHeader)
	if raw == "" {
		return observed, nil
	}

	return decodeUploadChecksum(observed, raw)
}

func validUploadHead(observed application.MediaUploadObservation, header http.Header) bool {
	return observed.ByteLength > 0 && observed.ByteLength <= media.MaxUploadBytes &&
		observed.ContentType != "" && len(observed.ContentType) <= media.MaxUploadMIMEBytes &&
		validUploadIdentity(observed) &&
		header.Get("Content-Encoding") == "" && header.Get("X-Amz-Checksum-Type") != "COMPOSITE"
}

func validUploadIdentity(observed application.MediaUploadObservation) bool {
	return len(observed.ETag) <= maxUploadETagBytes && uploadETagShape.MatchString(observed.ETag) &&
		len(observed.Version) <= maxUploadVersionBytes &&
		(observed.Version == "" || uploadVersionShape.MatchString(observed.Version))
}

func decodeUploadChecksum(
	observed application.MediaUploadObservation, raw string,
) (application.MediaUploadObservation, error) {
	if len(raw) != base64.StdEncoding.EncodedLen(sha256.Size) {
		return application.MediaUploadObservation{}, application.ErrMediaUploadObjectMismatch
	}

	value, err := base64.StdEncoding.Strict().DecodeString(raw)
	if err != nil || len(value) != sha256.Size {
		return application.MediaUploadObservation{}, application.ErrMediaUploadObjectMismatch
	}

	observed.Checksum, observed.HasChecksum = [sha256.Size]byte(value), true

	return observed, nil
}
