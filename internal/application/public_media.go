package application

import (
	"context"
	"errors"
	"fmt"

	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/locale"
	"github.com/RevoTale/cms-go/internal/core/media"
)

// PublicMedia is the visible exact-locale text and verified image metadata.
type PublicMedia struct {
	ID         identifier.ID
	Text       media.LocalizedText
	MIME       string
	ByteLength int64
	Width      int32
	Height     int32
}

// PublicMediaStore returns the current live media projection for one exact locale.
type PublicMediaStore interface {
	FindPublicMedia(ctx context.Context, mediaID identifier.ID, code locale.Code) (PublicMedia, bool, error)
}

// ErrInvalidPublicMediaSelector identifies an invalid CMS media ID or locale.
var ErrInvalidPublicMediaSelector = errors.New("invalid public media selector")

// PublicMediaReader validates selectors and delegates bounded metadata reads.
type PublicMediaReader struct{ store PublicMediaStore }

// NewPublicMediaReader binds the read-only public media port.
func NewPublicMediaReader(store PublicMediaStore) *PublicMediaReader {
	return &PublicMediaReader{store: store}
}

// ByID finds visible media with text in one enabled locale.
func (service *PublicMediaReader) ByID(
	ctx context.Context, mediaID identifier.ID, code locale.Code,
) (PublicMedia, bool, error) {
	_, err := locale.Parse(string(code))
	if !mediaID.IsV7() || err != nil {
		var absent PublicMedia

		return absent, false, ErrInvalidPublicMediaSelector
	}

	result, found, err := service.store.FindPublicMedia(ctx, mediaID, code)
	if err != nil {
		return PublicMedia{}, false, fmt.Errorf("find public media: %w", err)
	}

	return result, found, nil
}
