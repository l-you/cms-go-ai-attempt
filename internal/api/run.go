// Package api composes the public API process without exposing worker/provider administration.
package api

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"time"

	"github.com/RevoTale/cms-go/internal/adapters/idnahost"
	"github.com/RevoTale/cms-go/internal/adapters/markdown"
	"github.com/RevoTale/cms-go/internal/adapters/postgres"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/config"
	"github.com/RevoTale/cms-go/internal/transport"
	"github.com/RevoTale/cms-go/internal/transport/graphql"
)

// Run verifies storage/schema before binding and owns all API resources until bounded shutdown.
func Run(ctx context.Context, configuration config.Config, logger *slog.Logger) error {
	admin, closeAdmin, err := openStaticAdmin(configuration.AdminExportPath,
		configuration.MediaStorage.Endpoint, configuration.MediaDownloadStorage.Endpoint)
	if err != nil {
		return err
	}
	defer closeAdmin()

	pool, err := postgres.Open(ctx, configuration.DatabaseURL.Value(), configuration.PoolMaxConnections)
	if err != nil {
		return fmt.Errorf("initialize API database: %w", err)
	}
	defer pool.Close()

	queries, err := composeReadyReadServices(ctx, pool, configuration.MediaDownloadStorage)
	if err != nil {
		return err
	}

	mutations, err := composeLocalCommands(
		postgres.NewProvisionStore(pool), postgres.NewAuthorityStore(pool), postgres.NewPostDraftStore(pool),
		postgres.NewPostCreationStore(pool), postgres.NewPostSharedDraftStore(pool), postgres.NewPostPublishStore(pool),
		postgres.NewPostRestoreStore(pool), postgres.NewPostUnpublishStore(pool), postgres.NewPostWideUnpublishStore(pool),
		postgres.NewPostDeleteStore(pool))
	if err != nil {
		return err
	}

	authorMutations, err := composeAuthorMutations(
		postgres.NewAuthorCreationStore(pool), postgres.NewAuthorTranslationStore(pool), postgres.NewAuthorSharedStore(pool))
	if err != nil {
		return err
	}

	tags, links, err := composeTagAndLinkMutations(
		postgres.NewTagCreationStore(pool), postgres.NewTagWriteStore(pool),
		postgres.NewExternalLinkCreationStore(pool), postgres.NewExternalLinkRestoreStore(pool),
		postgres.NewExternalLinkWriteStore(pool),
	)
	if err != nil {
		return err
	}

	mutations.authors, mutations.tags, mutations.links = authorMutations, tags, links

	mutations.media, err = composeMediaMutations(configuration.MediaStorage,
		postgres.NewMediaUploadIntentStore(pool), postgres.NewMediaTranslationStore(pool), postgres.NewMediaDeleteStore(pool))
	if err != nil {
		return err
	}

	resources, err := composeAuthentication(configuration.Authentication, postgres.NewUserReader(pool))
	if err != nil {
		return err
	}

	defer resources.close()

	server, err := composeServer(configuration, queries, mutations, postgres.NewReadiness(pool), resources, admin, logger)
	if err != nil {
		return err
	}

	return serveAPI(ctx, configuration.ListenAddress, server, logger)
}

func serveAPI(ctx context.Context, address string, server *transport.Server, logger *slog.Logger) error {
	var listen net.ListenConfig

	listener, err := listen.Listen(ctx, "tcp", address)
	if err != nil {
		return fmt.Errorf("bind API listener: %w", err)
	}

	logger.InfoContext(ctx, "api.listening", "address", listener.Addr().String(), "schema_version", postgres.SchemaVersion)

	err = server.Serve(ctx, listener)
	if err != nil {
		return fmt.Errorf("run API HTTP service: %w", err)
	}

	logger.InfoContext(context.WithoutCancel(ctx), "api.stopped")

	return nil
}

func verifyStartup(ctx context.Context, readiness application.Readiness) error {
	const deadline = 3 * time.Second

	bounded, cancel := context.WithTimeout(ctx, deadline)
	defer cancel()

	err := readiness.Ready(bounded)
	if err != nil {
		return fmt.Errorf("verify API schema: %w", err)
	}

	return nil
}

type localQueryServices struct {
	mediaDownload *application.MediaDownloadService
	uploadStatus  *application.MediaUploadStatusService
	locales       *application.Locales
	posts         *application.PublicPosts
	authors       *application.PublicAuthors
	tags          *application.PublicTags
	links         *application.PublicExternalLinks
	media         *application.PublicMediaReader
	adminAuthors  *application.AdminAuthors
	adminTags     *application.AdminTags
	adminMedia    *application.AdminMedia
	adminLinks    *application.AdminExternalLinks
	postEditor    *application.PostEditor
	postHistory   *application.PostHistory
}

type localMutationServices struct {
	media           localMediaMutations
	provisioning    *application.Provisioning
	authority       *application.AuthorityManagement
	authors         localAuthorMutations
	tags            localTagMutations
	links           localLinkMutations
	postDraft       *application.PostDraftService
	postCreation    *application.PostCreationService
	postSharedDraft *application.PostSharedDraftService
	postPublish     *application.PostPublishService
	postRestore     *application.PostRestoreService
	postVisibility  localPostVisibility
}

type localPostVisibility struct {
	unpublish    *application.PostUnpublishService
	unpublishAll *application.PostWideUnpublishService
	delete       *application.PostDeleteService
}

type localLinkMutations struct {
	creation *application.ExternalLinkCreationService
	restore  *application.ExternalLinkRestoreService
	write    *application.ExternalLinkWriteService
}

type localAuthorMutations struct {
	creation    *application.AuthorCreationService
	translation *application.AuthorTranslationService
	shared      *application.AuthorSharedService
}

func composeAuthorMutations(
	creationStore application.AuthorCreationStore, translationStore application.AuthorTranslationStore,
	sharedStore application.AuthorSharedStore,
) (localAuthorMutations, error) {
	creation, err := application.NewAuthorCreationService(creationStore)
	if err != nil {
		return localAuthorMutations{}, fmt.Errorf("compose author creation: %w", err)
	}

	translation, err := application.NewAuthorTranslationService(translationStore)
	if err != nil {
		return localAuthorMutations{}, fmt.Errorf("compose author translation: %w", err)
	}

	shared, err := application.NewAuthorSharedService(sharedStore)
	if err != nil {
		return localAuthorMutations{}, fmt.Errorf("compose shared author writes: %w", err)
	}

	return localAuthorMutations{creation: creation, translation: translation, shared: shared}, nil
}

func composeServer(
	configuration config.Config, queries localQueryServices,
	mutations localMutationServices,
	readiness application.Readiness,
	resources *authenticationResources, admin *transport.StaticAdmin, logger *slog.Logger,
) (*transport.Server, error) {
	const (
		readinessTimeout = time.Second
		readTimeout      = 5 * time.Second
		shutdownTimeout  = 5 * time.Second
	)

	endpoint, err := graphql.NewHandler(queries.locales, graphql.Options{
		PublicPosts: queries.posts, PublicAuthors: queries.authors, PublicTags: queries.tags,
		MediaDownload: queries.mediaDownload,
		PublicLinks:   queries.links, PublicMedia: queries.media, MediaUploadStatus: queries.uploadStatus,
		AdminAuthors: queries.adminAuthors, AdminTags: queries.adminTags,
		AdminMedia: queries.adminMedia, AdminLinks: queries.adminLinks,
		PostEditor: queries.postEditor, PostHistory: queries.postHistory,
		Auth: resources.service, SessionBudget: resources.gateway.AllowSessionLookup,
		Provisioning: mutations.provisioning, Authority: mutations.authority, AuthorCreation: mutations.authors.creation,
		AuthorTranslation: mutations.authors.translation, AuthorShared: mutations.authors.shared,
		TagCreation: mutations.tags.creation, TagWrites: mutations.tags.writes,
		LinkCreation: mutations.links.creation, LinkRestore: mutations.links.restore, LinkHostMapper: idnahost.ASCII,
		LinkWrite:       mutations.links.write,
		PostDraft:       mutations.postDraft,
		PostCreation:    mutations.postCreation,
		PostSharedDraft: mutations.postSharedDraft,
		PostPublish:     mutations.postPublish,
		PostRestore:     mutations.postRestore,
		PostUnpublish:   mutations.postVisibility.unpublish, PostWideUnpublish: mutations.postVisibility.unpublishAll,
		PostDelete:   mutations.postVisibility.delete,
		MediaUploads: mutations.media.uploads, MediaTranslation: mutations.media.translation,
		MediaDelete:    mutations.media.delete,
		AllowedOrigins: configuration.AllowedOrigins,
		JobBudget:      resources.gateway.AllowJobSubmission,
		Limits:         configuration.Limits, Introspection: configuration.Environment != config.Production,
		Logger: logger,
	})
	if err != nil {
		return nil, fmt.Errorf("compose GraphQL: %w", err)
	}

	health := transport.NewHealth(readiness, readinessTimeout)

	router, err := transport.NewRouterWithAdmin(endpoint, resources.gateway, health, admin)
	if err != nil {
		return nil, fmt.Errorf("compose API router: %w", err)
	}

	server, err := transport.NewServer(router, health, transport.ServerSettings{
		ReadTimeout: readTimeout, ShutdownTimeout: shutdownTimeout,
		WriteTimeout: max(configuration.Limits.ReadTimeout, configuration.Limits.WriteTimeout) + readTimeout,
	})
	if err != nil {
		return nil, fmt.Errorf("compose HTTP server: %w", err)
	}

	return server, nil
}

func composeTagAndLinkMutations(
	tagCreation application.TagCreationStore, tagWrites application.TagWriteStore,
	linkStore application.ExternalLinkCreationStore, restoreStore application.ExternalLinkRestoreStore,
	writeStore application.ExternalLinkWriteStore,
) (localTagMutations, localLinkMutations, error) {
	tags, err := composeTagMutations(tagCreation, tagWrites)
	if err != nil {
		return tags, localLinkMutations{}, err
	}

	links, err := application.NewExternalLinkCreationService(linkStore)
	if err != nil {
		return tags, localLinkMutations{}, fmt.Errorf("compose external link creation: %w", err)
	}

	restore, err := application.NewExternalLinkRestoreService(restoreStore)
	if err != nil {
		return tags, localLinkMutations{}, fmt.Errorf("compose external link restore: %w", err)
	}

	write, err := application.NewExternalLinkWriteService(writeStore)
	if err != nil {
		return tags, localLinkMutations{}, fmt.Errorf("compose external link write: %w", err)
	}

	return tags, localLinkMutations{creation: links, restore: restore, write: write}, nil
}

func composeLocalCommands(
	provisionStore application.ProvisionStore, authorityStore application.AuthorityStore,
	draftStore application.PostDraftStore, creationStore application.PostCreationStore,
	sharedStore application.PostSharedDraftStore, publishStore application.PostPublishStore,
	restoreStore application.PostRestoreStore, unpublishStore application.PostUnpublishStore,
	wideUnpublishStore application.PostWideUnpublishStore, deleteStore application.PostDeleteStore,
) (localMutationServices, error) {
	var mutations localMutationServices

	provisioning, err := application.NewProvisioning(provisionStore)
	if err != nil {
		return mutations, fmt.Errorf("compose identity provisioning: %w", err)
	}

	authority, err := application.NewAuthorityManagement(authorityStore)
	if err != nil {
		return mutations, fmt.Errorf("compose user authority management: %w", err)
	}

	draft, err := application.NewPostDraftService(draftStore, markdown.References)
	if err != nil {
		return mutations, fmt.Errorf("compose localized draft saves: %w", err)
	}

	creation, err := application.NewPostCreationService(creationStore, markdown.References)
	if err != nil {
		return mutations, fmt.Errorf("compose post creation: %w", err)
	}

	mutations.provisioning, mutations.authority, mutations.postDraft = provisioning, authority, draft

	shared, err := application.NewPostSharedDraftService(sharedStore)
	if err != nil {
		return mutations, fmt.Errorf("compose shared post draft saves: %w", err)
	}

	publish, err := application.NewPostPublishService(publishStore)
	if err != nil {
		return mutations, fmt.Errorf("compose post publication: %w", err)
	}

	restore, err := application.NewPostRestoreService(restoreStore)
	if err != nil {
		return mutations, fmt.Errorf("compose post restore: %w", err)
	}

	visibility, err := composePostVisibility(unpublishStore, wideUnpublishStore, deleteStore)
	if err != nil {
		return mutations, err
	}

	mutations.postCreation, mutations.postSharedDraft, mutations.postPublish = creation, shared, publish
	mutations.postRestore, mutations.postVisibility = restore, visibility

	return mutations, nil
}

func composePostVisibility(
	scope application.PostUnpublishStore, whole application.PostWideUnpublishStore, deletion application.PostDeleteStore,
) (localPostVisibility, error) {
	unpublish, err := application.NewPostUnpublishService(scope)
	if err != nil {
		return localPostVisibility{}, fmt.Errorf("compose post unpublication: %w", err)
	}

	unpublishAll, err := application.NewPostWideUnpublishService(whole)
	if err != nil {
		return localPostVisibility{}, fmt.Errorf("compose whole-post withdrawal: %w", err)
	}

	deletePost, err := application.NewPostDeleteService(deletion)
	if err != nil {
		return localPostVisibility{}, fmt.Errorf("compose post deletion: %w", err)
	}

	return localPostVisibility{unpublish: unpublish, unpublishAll: unpublishAll, delete: deletePost}, nil
}
