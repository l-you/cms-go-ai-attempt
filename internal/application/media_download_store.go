package application

import (
	"context"

	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/media"
)

// MediaDownloadStore resolves verified live file identity independently of localized text.
type MediaDownloadStore interface {
	FindMediaDownloadBlob(ctx context.Context, mediaID identifier.ID) (media.BlobIdentity, bool, error)
}
