package application

import (
	"context"
	"time"

	"github.com/RevoTale/cms-go/internal/core/media"
)

// MediaDownloadLifetime is the owner-approved maximum bearer-grant lifetime.
const MediaDownloadLifetime = time.Minute

// MediaDownloadSigner grants direct GET access to one verified blob.
type MediaDownloadSigner interface {
	SignMediaDownloadGET(ctx context.Context, blob media.BlobIdentity, now time.Time) (MediaDownloadGET, error)
}

// MediaDownloadGET keeps the signed bearer URL out of diagnostic formatting.
type MediaDownloadGET struct {
	signedURL string
	ExpiresAt time.Time `json:"expiresAt"`
}

// NewMediaDownloadGET carries a trusted signing adapter's result to a delivery boundary.
func NewMediaDownloadGET(signedURL string, expiresAt time.Time) MediaDownloadGET {
	return MediaDownloadGET{signedURL: signedURL, ExpiresAt: expiresAt}
}

// URL reveals the bearer grant only to its intended recipient.
func (grant MediaDownloadGET) URL() string { return grant.signedURL }

// String redacts diagnostic formatting of a private read grant.
func (MediaDownloadGET) String() string { return "[signed media download]" }

// GoString redacts Go-syntax diagnostic formatting too.
func (grant MediaDownloadGET) GoString() string { return grant.String() }
