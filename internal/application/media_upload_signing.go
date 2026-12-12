package application

import (
	"context"
	"errors"
	"time"

	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/media"
)

// ErrMediaUploadExpired identifies an intent past its signing deadline.
var ErrMediaUploadExpired = errors.New("media upload intent expired")

// MediaUploadSigner creates a short-lived PUT grant for a previously committed intent.
type MediaUploadSigner interface {
	SignMediaUploadPUT(
		ctx context.Context, intent MediaUploadIntent, metadata media.UploadMetadata, now time.Time,
	) (MediaUploadPUT, error)
}

// MediaUploadPUT contains the signed headers a browser must send with a known-length File.
type MediaUploadPUT struct {
	signedURL      string
	ContentType    string
	ChecksumSHA256 string
	ExpiresAt      time.Time
}

// NewMediaUploadPUT carries the result of a trusted signing adapter to the API wire boundary.
func NewMediaUploadPUT(signedURL, contentType, checksum string, expiresAt time.Time) MediaUploadPUT {
	return MediaUploadPUT{
		signedURL: signedURL, ContentType: contentType, ChecksumSHA256: checksum, ExpiresAt: expiresAt,
	}
}

// URL reveals the bearer grant only for its intended recipient.
func (put MediaUploadPUT) URL() string { return put.signedURL }

// String keeps bearer grants out of diagnostic formatting.
func (MediaUploadPUT) String() string { return "[signed media upload]" }

// GoString keeps bearer grants out of Go-syntax diagnostic formatting.
func (put MediaUploadPUT) GoString() string { return put.String() }

// ErrMediaUploadGrantUnavailable redacts signer configuration and provider failures.
var ErrMediaUploadGrantUnavailable = errors.New("media upload grant unavailable")

// MediaUploadGrant contains the upload identity and browser transfer authorization.
type MediaUploadGrant struct {
	UploadID identifier.ID
	PUT      MediaUploadPUT
}

// MediaUploadService issues grants only after their declarations are durable.
type MediaUploadService struct {
	intents *MediaUploadIntentService
	signer  MediaUploadSigner
}

// NewMediaUploadService binds the intent service and storage signer.
func NewMediaUploadService(intents *MediaUploadIntentService, signer MediaUploadSigner) (*MediaUploadService, error) {
	if intents == nil || signer == nil {
		return nil, ErrMediaUploadGrantUnavailable
	}

	return &MediaUploadService{intents: intents, signer: signer}, nil
}

// Create commits or replays the intent before asking storage to authorize a PUT.
func (service *MediaUploadService) Create(
	ctx context.Context, authorization Authorization, command identifier.ID, metadata media.UploadMetadata,
) (MediaUploadGrant, error) {
	if service == nil || service.intents == nil || service.signer == nil {
		return MediaUploadGrant{}, ErrMediaUploadGrantUnavailable
	}

	intent, err := service.intents.Create(ctx, authorization, command, metadata)
	if err != nil {
		return MediaUploadGrant{}, err
	}

	put, err := service.signer.SignMediaUploadPUT(ctx, intent, metadata, time.Now())
	if err != nil {
		return MediaUploadGrant{}, localCommandFailure(err, ErrMediaUploadGrantUnavailable, ErrMediaUploadExpired)
	}

	return MediaUploadGrant{UploadID: intent.ID, PUT: put}, nil
}
