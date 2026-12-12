package graphql_test

import (
	"context"
	"fmt"
	"log/slog"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/config"
	"github.com/RevoTale/cms-go/internal/core/locale"
	"github.com/RevoTale/cms-go/internal/transport/graphql"
)

type storeBehavior uint8

const (
	behaviorRead storeBehavior = iota + 1
	behaviorWait
	behaviorPanic
	behaviorError
)

type countedLocaleStore struct {
	calls    *atomic.Int64
	behavior storeBehavior
}

func (store countedLocaleStore) List(ctx context.Context) ([]locale.Locale, error) {
	store.calls.Add(1)

	switch store.behavior {
	case behaviorRead:
		return []locale.Locale{{Code: locale.English, Enabled: true, IsDefault: true, DisplayName: "English"}}, nil
	case behaviorWait:
		<-ctx.Done()

		return nil, fmt.Errorf("locale fixture wait: %w", ctx.Err())
	case behaviorPanic:
		panic("secret panic payload")
	case behaviorError:
		return nil, fixtureFailureError{}
	default:
		return nil, fixtureFailureError{}
	}
}

type fixtureFailureError struct{}

func (fixtureFailureError) Error() string { return "secret database credential" }

func testOptions(t *testing.T) graphql.Options {
	t.Helper()

	configuration, err := config.Load([]string{
		"CMS_ENV=test", "CMS_LISTEN=:8080", "CMS_DATABASE_URL=postgres://postgres/cms",
		"CMS_ALLOWED_ORIGINS=http://localhost:8080",
		"CMS_PUBLIC_ORIGIN=http://localhost:8080", "CMS_ORY_PUBLIC_ORIGIN=http://127.0.0.1:4433",
	})
	require.NoError(t, err)

	return graphql.Options{
		MediaUploadStatus: nil,
		Auth:              nil, SessionBudget: nil, Provisioning: nil, Authority: nil,
		AuthorCreation: nil, AuthorTranslation: nil, AuthorShared: nil, TagCreation: nil, TagWrites: nil,
		LinkCreation: nil, LinkRestore: nil, LinkWrite: nil, LinkHostMapper: nil, PostDraft: nil, PostCreation: nil,
		PostSharedDraft: nil, PostEditor: nil, PostHistory: nil, PostPublish: nil, PostRestore: nil,
		PostUnpublish: nil, PostWideUnpublish: nil,
		PostDelete:   nil,
		MediaUploads: graphql.MediaUploadServices{Create: nil, Finalize: nil}, MediaTranslation: nil, MediaDelete: nil,
		PublicPosts: nil, PublicAuthors: nil, PublicTags: nil,
		AdminAuthors: nil, AdminTags: nil, AdminMedia: nil, AdminLinks: nil, JobBudget: nil,
		MediaDownload: nil, PublicLinks: nil, PublicMedia: nil,
		AllowedOrigins: configuration.AllowedOrigins,
		Limits:         configuration.Limits, Introspection: true,
		Logger: slog.New(slog.DiscardHandler),
	}
}

func testHandler(t *testing.T, options graphql.Options, behavior storeBehavior) (*graphql.Handler, *atomic.Int64) {
	t.Helper()

	calls := &atomic.Int64{}
	service := application.NewLocales(countedLocaleStore{calls: calls, behavior: behavior})
	handler, err := graphql.NewHandler(service, options)
	require.NoError(t, err)

	return handler, calls
}
