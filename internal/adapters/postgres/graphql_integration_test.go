//go:build integration

package postgres_test

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/config"
	"github.com/RevoTale/cms-go/internal/transport/graphql"
)

func TestPublicLocalesGraphQL(t *testing.T) {
	t.Parallel()

	service := application.NewLocales(postgres.NewLocaleReader(localeConnection(t)))
	handler := localeGraphQLHandler(t, service)
	body := `{"query":"{ publicLocales { code displayName isDefault } }"}`
	request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/graphql", strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")

	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	require.Equal(t, http.StatusOK, response.Code)

	var decoded struct {
		Data struct {
			PublicLocales []struct {
				Code        string `json:"code"`
				DisplayName string `json:"displayName"`
				IsDefault   bool   `json:"isDefault"`
			} `json:"publicLocales"`
		} `json:"data"`
		Errors []json.RawMessage `json:"errors"`
	}

	require.NoError(t, json.Unmarshal(response.Body.Bytes(), &decoded))
	assert.Empty(t, decoded.Errors)
	require.Len(t, decoded.Data.PublicLocales, 8)
	assert.Equal(t, "EN_US", decoded.Data.PublicLocales[0].Code)
	assert.Equal(t, "English", decoded.Data.PublicLocales[0].DisplayName)
	assert.True(t, decoded.Data.PublicLocales[0].IsDefault)
	assert.Equal(t, "UK_UA", decoded.Data.PublicLocales[1].Code)
}

func localeGraphQLHandler(t *testing.T, service *application.Locales) *graphql.Handler {
	t.Helper()

	endpoint, err := graphql.NewHandler(service, localeGraphQLOptions(t))
	require.NoError(t, err)

	return endpoint
}

func localeGraphQLOptions(t *testing.T) graphql.Options {
	t.Helper()

	configuration, err := config.Load([]string{
		"CMS_ENV=test", "CMS_LISTEN=:8080", "CMS_DATABASE_URL=postgres://postgres/cms",
		"CMS_ALLOWED_ORIGINS=http://localhost:8080",
		"CMS_PUBLIC_ORIGIN=http://localhost:8080", "CMS_ORY_PUBLIC_ORIGIN=http://127.0.0.1:4433",
	})
	require.NoError(t, err)

	return graphql.Options{
		MediaUploadStatus: nil,
		PostEditor:        nil, PostHistory: nil, PublicPosts: nil,
		Auth: nil, SessionBudget: nil, Authority: nil,
		AuthorCreation: nil, AuthorTranslation: nil, AuthorShared: nil, TagCreation: nil, TagWrites: nil,
		LinkCreation: nil, LinkRestore: nil, LinkWrite: nil, LinkHostMapper: nil, PostDraft: nil, PostCreation: nil,
		PostSharedDraft: nil, PostPublish: nil, PostRestore: nil, PostUnpublish: nil, PostWideUnpublish: nil,
		PostDelete:   nil,
		MediaUploads: graphql.MediaUploadServices{Create: nil, Finalize: nil}, MediaTranslation: nil, MediaDelete: nil,
		PublicAuthors: nil, PublicTags: nil, AdminAuthors: nil, AdminTags: nil, AdminMedia: nil, AdminLinks: nil,
		Provisioning: nil, JobBudget: nil,
		MediaDownload: nil, PublicLinks: nil, PublicMedia: nil,
		AllowedOrigins: configuration.AllowedOrigins,
		Limits:         configuration.Limits, Introspection: true,
		Logger: slog.New(slog.DiscardHandler),
	}
}
