// Package api composes the public API process without exposing worker/provider administration.
package api

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"time"

	"github.com/RevoTale/cms-go/internal/adapters/postgres"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/config"
	"github.com/RevoTale/cms-go/internal/transport"
	"github.com/RevoTale/cms-go/internal/transport/graphql"
)

// Run verifies storage/schema before binding and owns all API resources until bounded shutdown.
func Run(ctx context.Context, configuration config.Config, logger *slog.Logger) error {
	admin, closeAdmin, err := openStaticAdmin(configuration.AdminExportPath)
	if err != nil {
		return err
	}
	defer closeAdmin()

	pool, err := postgres.Open(ctx, configuration.DatabaseURL.Value(), configuration.PoolMaxConnections)
	if err != nil {
		return fmt.Errorf("initialize API database: %w", err)
	}
	defer pool.Close()

	err = verifyStartup(ctx, postgres.NewAPIReadiness(pool))
	if err != nil {
		return err
	}

	readiness := postgres.NewReadiness(pool)
	queries := localQueryServices{
		locales:      application.NewLocales(postgres.NewLocaleReader(pool)),
		authors:      application.NewPublicAuthors(postgres.NewPublicAuthorReader(pool)),
		tags:         application.NewPublicTags(postgres.NewPublicTagReader(pool)),
		adminAuthors: application.NewAdminAuthors(postgres.NewAdminAuthorReader(pool)),
		adminTags:    application.NewAdminTags(postgres.NewAdminTagReader(pool)),
	}

	provisioning, err := application.NewProvisioning(postgres.NewProvisionStore(pool))
	if err != nil {
		return fmt.Errorf("compose identity provisioning: %w", err)
	}

	authority, err := application.NewAuthorityManagement(postgres.NewAuthorityStore(pool))
	if err != nil {
		return fmt.Errorf("compose user authority management: %w", err)
	}

	authorMutations, err := composeAuthorMutations(
		postgres.NewAuthorCreationStore(pool), postgres.NewAuthorTranslationStore(pool), postgres.NewAuthorSharedStore(pool),
	)
	if err != nil {
		return err
	}

	tagMutations, err := composeTagMutations(postgres.NewTagCreationStore(pool), postgres.NewTagWriteStore(pool))
	if err != nil {
		return err
	}

	mutations := localMutationServices{
		provisioning: provisioning, authority: authority, authors: authorMutations, tags: tagMutations,
	}

	resources, err := composeAuthentication(configuration.Authentication, postgres.NewUserReader(pool))
	if err != nil {
		return err
	}

	defer resources.close()

	server, err := composeServer(configuration, queries, mutations, readiness, resources, admin, logger)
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
	locales      *application.Locales
	authors      *application.PublicAuthors
	tags         *application.PublicTags
	adminAuthors *application.AdminAuthors
	adminTags    *application.AdminTags
}

type localMutationServices struct {
	provisioning *application.Provisioning
	authority    *application.AuthorityManagement
	authors      localAuthorMutations
	tags         localTagMutations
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
		PublicAuthors: queries.authors, PublicTags: queries.tags,
		AdminAuthors: queries.adminAuthors, AdminTags: queries.adminTags,
		Auth: resources.service, SessionBudget: resources.gateway.AllowSessionLookup,
		Provisioning: mutations.provisioning, Authority: mutations.authority, AuthorCreation: mutations.authors.creation,
		AuthorTranslation: mutations.authors.translation, AuthorShared: mutations.authors.shared,
		TagCreation: mutations.tags.creation, TagWrites: mutations.tags.writes,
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
