// Package s3 adapts S3 object storage without exposing its SDK outside the adapter.
package s3

import (
	"context"
	"encoding/base64"
	"errors"
	"net/http"
	"net/netip"
	"net/url"
	"regexp"
	"strconv"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	v4 "github.com/aws/aws-sdk-go-v2/aws/signer/v4"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/media"
)

const checksumHeader = "X-Amz-Checksum-Sha256"

var (
	// ErrUploadSigningInvalid identifies an invalid signer configuration or declaration.
	ErrUploadSigningInvalid = errors.New("invalid S3 upload signing scope")
	// ErrUploadSigningUnavailable hides provider or signature errors from diagnostics.
	ErrUploadSigningUnavailable = errors.New("S3 upload signing unavailable")
	bucketShape                 = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{1,61}[a-z0-9]$`)
	regionShape                 = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,62}$`)
)

// UploadSigner presigns path-style PUT requests without reading or transferring object bytes.
type UploadSigner struct {
	endpoint    url.URL
	bucket      string
	region      string
	credentials aws.CredentialsProvider
	signer      *v4.Signer
}

// NewUploadSigner uses one configured storage origin, bucket and signing region.
func NewUploadSigner(
	endpoint, bucket, region string, credentials aws.CredentialsProvider,
) (*UploadSigner, error) {
	parsed, err := parseUploadOrigin(endpoint)
	if err != nil || credentials == nil || !bucketShape.MatchString(bucket) || !regionShape.MatchString(region) {
		return nil, ErrUploadSigningInvalid
	}

	return &UploadSigner{
		endpoint: parsed, bucket: bucket, region: region, credentials: credentials,
		signer: v4.NewSigner(func(options *v4.SignerOptions) {
			options.DisableHeaderHoisting = true
			options.DisableURIPathEscaping = true
		}),
	}, nil
}

// SignMediaUploadPUT limits the grant to the original intent and any earlier credentials expiry.
func (adapter *UploadSigner) SignMediaUploadPUT(
	ctx context.Context, intent application.MediaUploadIntent, metadata media.UploadMetadata, now time.Time,
) (application.MediaUploadPUT, error) {
	if adapter == nil || adapter.signer == nil || ctx == nil || !validUploadSigningInput(intent, metadata, now) {
		return application.MediaUploadPUT{}, ErrUploadSigningInvalid
	}

	if !intent.ExpiresAt.Truncate(time.Second).After(now) {
		return application.MediaUploadPUT{}, application.ErrMediaUploadExpired
	}

	credentials, err := adapter.credentials.Retrieve(ctx)
	if err != nil || !credentials.HasKeys() {
		return application.MediaUploadPUT{}, ErrUploadSigningUnavailable
	}

	expires := uploadSigningDeadline(intent.ExpiresAt, credentials)
	if !expires.After(now) {
		return application.MediaUploadPUT{}, application.ErrMediaUploadExpired
	}

	return adapter.signPUT(ctx, intent.TemporaryKey, metadata, credentials, now.UTC().Truncate(time.Second), expires)
}

func uploadSigningDeadline(expiry time.Time, credentials aws.Credentials) time.Time {
	if credentials.CanExpire && credentials.Expires.Before(expiry) {
		expiry = credentials.Expires
	}

	return expiry.UTC().Truncate(time.Second)
}

func (adapter *UploadSigner) signPUT(
	ctx context.Context, key string, metadata media.UploadMetadata, credentials aws.Credentials, now, expires time.Time,
) (application.MediaUploadPUT, error) {
	target := adapter.endpoint
	target.Path = "/" + adapter.bucket + "/" + key

	query := make(url.Values)
	query.Set("X-Amz-Expires", strconv.FormatInt(int64(expires.Sub(now)/time.Second), 10))
	target.RawQuery = query.Encode()

	request, err := http.NewRequestWithContext(ctx, http.MethodPut, target.String(), http.NoBody)
	if err != nil {
		return application.MediaUploadPUT{}, ErrUploadSigningUnavailable
	}

	request.ContentLength = metadata.ByteLength()
	request.Header.Set("Content-Type", metadata.MIME())

	var checksum string

	if digest, present := metadata.SHA256(); present {
		checksum = base64.StdEncoding.EncodeToString(digest[:])
		request.Header.Set(checksumHeader, checksum)
	}

	signed, _, err := adapter.signer.PresignHTTP(ctx, credentials, request, "UNSIGNED-PAYLOAD", "s3", adapter.region, now)
	if err != nil {
		return application.MediaUploadPUT{}, ErrUploadSigningUnavailable
	}

	return application.NewMediaUploadPUT(signed, metadata.MIME(), checksum, expires), nil
}

func validUploadSigningInput(intent application.MediaUploadIntent, metadata media.UploadMetadata, now time.Time) bool {
	key, err := media.TemporaryUploadKey(intent.ID)

	return err == nil && key == intent.TemporaryKey && metadata.Valid() && !intent.CreatedAt.IsZero() &&
		!now.Before(intent.CreatedAt) && intent.ExpiresAt.Sub(intent.CreatedAt) == media.UploadLifetime
}

func parseUploadOrigin(value string) (url.URL, error) {
	parsed, err := url.Parse(value)
	if err != nil || parsed.Hostname() == "" {
		return url.URL{}, ErrUploadSigningInvalid
	}

	var origin url.URL

	origin.Scheme, origin.Host = parsed.Scheme, parsed.Host

	canonical := origin.String()
	if value != canonical && value != canonical+"/" {
		return url.URL{}, ErrUploadSigningInvalid
	}

	if origin.Scheme == "https" {
		return origin, nil
	}

	address, err := netip.ParseAddr(parsed.Hostname())
	if parsed.Scheme != "http" || err != nil || !address.IsLoopback() {
		return url.URL{}, ErrUploadSigningInvalid
	}

	return origin, nil
}
