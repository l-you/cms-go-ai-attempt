package application

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/RevoTale/cms-go/internal/core/identifier"
)

// ErrMediaDownloadUnavailable redacts unavailable storage and signing details.
var ErrMediaDownloadUnavailable = errors.New("media download unavailable")

// MediaDownloadService signs only verified file identities observed live in storage.
type MediaDownloadService struct {
	store  MediaDownloadStore
	signer MediaDownloadSigner
}

// NewMediaDownloadService binds the live-file reader and scoped private-bucket signer.
func NewMediaDownloadService(store MediaDownloadStore, signer MediaDownloadSigner) (*MediaDownloadService, error) {
	if store == nil || signer == nil {
		return nil, ErrMediaDownloadUnavailable
	}

	return &MediaDownloadService{store: store, signer: signer}, nil
}

// ByID grants public file access, preserving the legacy shared media read policy.
func (service *MediaDownloadService) ByID(
	ctx context.Context, mediaID identifier.ID,
) (MediaDownloadGET, bool, error) {
	var absent MediaDownloadGET
	if service == nil || service.store == nil || service.signer == nil {
		return absent, false, ErrMediaDownloadUnavailable
	}

	if !mediaID.IsV7() {
		return absent, false, nil
	}

	observed := time.Now()

	blob, found, err := service.store.FindMediaDownloadBlob(ctx, mediaID)
	if err != nil {
		return absent, false, fmt.Errorf("read download eligibility: %w", err)
	}

	if !found {
		return absent, false, nil
	}

	grant, err := service.signer.SignMediaDownloadGET(ctx, blob, observed)
	if err != nil {
		return absent, false, localCommandFailure(err, ErrMediaDownloadUnavailable)
	}

	return grant, true, nil
}
