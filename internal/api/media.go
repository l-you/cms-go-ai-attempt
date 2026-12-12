package api

import (
	"fmt"

	"github.com/RevoTale/cms-go/internal/adapters/s3"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/config"
	"github.com/RevoTale/cms-go/internal/transport/graphql"
)

type mediaUploadStore interface {
	application.MediaUploadIntentStore
	application.MediaUploadFinalizationStore
}

type localMediaMutations struct {
	uploads     graphql.MediaUploadServices
	translation *application.MediaTranslationService
	delete      *application.MediaDeleteService
}

func composeMediaMutations(
	storage config.MediaStorage, uploadStore mediaUploadStore, translationStore application.MediaTranslationStore,
	deleteStore application.MediaDeleteStore,
) (localMediaMutations, error) {
	translation, err := application.NewMediaTranslationService(translationStore)
	if err != nil {
		return localMediaMutations{}, fmt.Errorf("compose media translation: %w", err)
	}

	deletion, err := application.NewMediaDeleteService(deleteStore)
	if err != nil {
		return localMediaMutations{}, fmt.Errorf("compose media deletion: %w", err)
	}

	uploads, err := composeMediaUploads(storage, uploadStore)
	if err != nil {
		return localMediaMutations{}, err
	}

	return localMediaMutations{uploads: uploads, translation: translation, delete: deletion}, nil
}

func composeMediaUploads(storage config.MediaStorage, store mediaUploadStore) (graphql.MediaUploadServices, error) {
	var services graphql.MediaUploadServices

	if storage.Endpoint == "" {
		return services, nil
	}

	credentials := s3.StaticUploadCredentials(storage.AccessKey.Value(), storage.SecretKey.Value())

	signer, err := s3.NewUploadSigner(storage.Endpoint, storage.Bucket, storage.Region, credentials)
	if err != nil {
		return services, fmt.Errorf("compose media signing: %w", err)
	}

	head, err := s3.NewUploadHeadReader(storage.Endpoint, storage.Bucket, storage.Region, credentials)
	if err != nil {
		return services, fmt.Errorf("compose media HEAD: %w", err)
	}

	intents, err := application.NewMediaUploadIntentService(store)
	if err != nil {
		return services, fmt.Errorf("compose upload intentions: %w", err)
	}

	services.Create, err = application.NewMediaUploadService(intents, signer)
	if err != nil {
		return graphql.MediaUploadServices{}, fmt.Errorf("compose media creation: %w", err)
	}

	services.Finalize, err = application.NewMediaUploadFinalizeService(store, head)
	if err != nil {
		return graphql.MediaUploadServices{}, fmt.Errorf("compose media finalization: %w", err)
	}

	return services, nil
}
