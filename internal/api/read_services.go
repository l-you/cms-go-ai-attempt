package api

import (
	"context"

	"github.com/RevoTale/cms-go/internal/adapters/postgres"
	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/config"
)

func composeReadyReadServices(
	ctx context.Context, database sqlgen.DBTX, storage config.MediaStorage,
) (localQueryServices, error) {
	err := verifyStartup(ctx, postgres.NewAPIReadiness(database))
	if err != nil {
		return localQueryServices{}, err
	}

	var downloads *application.MediaDownloadService

	if storage.Endpoint != "" {
		service, err := composeMediaDownload(storage, postgres.NewMediaDownloadReader(database))
		if err != nil {
			return localQueryServices{}, err
		}

		downloads = service
	}

	return localQueryServices{
		mediaDownload: downloads,
		locales:       application.NewLocales(postgres.NewLocaleReader(database)),
		posts:         application.NewPublicPosts(postgres.NewPublicPostReader(database)),
		authors:       application.NewPublicAuthors(postgres.NewPublicAuthorReader(database)),
		tags:          application.NewPublicTags(postgres.NewPublicTagReader(database)),
		links:         application.NewPublicExternalLinks(postgres.NewPublicExternalLinkReader(database)),
		media:         application.NewPublicMediaReader(postgres.NewPublicMediaReader(database)),
		uploadStatus:  application.NewMediaUploadStatusService(postgres.NewMediaUploadStatusReader(database)),
		adminAuthors:  application.NewAdminAuthors(postgres.NewAdminAuthorReader(database)),
		adminTags:     application.NewAdminTags(postgres.NewAdminTagReader(database)),
		adminMedia:    application.NewAdminMedia(postgres.NewAdminMediaReader(database)),
		adminLinks:    application.NewAdminExternalLinks(postgres.NewAdminExternalLinkReader(database)),
		postEditor:    application.NewPostEditor(postgres.NewPostEditorReader(database)),
		postHistory:   application.NewPostHistory(postgres.NewPostHistoryReader(database)),
	}, nil
}
