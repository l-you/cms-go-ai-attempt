package api

import (
	"fmt"

	"github.com/RevoTale/cms-go/internal/adapters/s3"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/config"
)

func composeMediaDownload(
	storage config.MediaStorage, store application.MediaDownloadStore,
) (*application.MediaDownloadService, error) {
	credentials := s3.StaticUploadCredentials(storage.AccessKey.Value(), storage.SecretKey.Value())

	signer, err := s3.NewBlobDownloadSigner(storage.Endpoint, storage.Bucket, storage.Region, credentials)
	if err != nil {
		return nil, fmt.Errorf("compose download signing: %w", err)
	}

	service, err := application.NewMediaDownloadService(store, signer)
	if err != nil {
		return nil, fmt.Errorf("compose media delivery: %w", err)
	}

	return service, nil
}
