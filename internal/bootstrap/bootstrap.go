package bootstrap

import (
	"fmt"

	"github.com/RevoTale/go-cms-rewrite/internal/adapters/auth"
	"github.com/RevoTale/go-cms-rewrite/internal/adapters/capabilities"
	"github.com/RevoTale/go-cms-rewrite/internal/adapters/db"
	graphadapter "github.com/RevoTale/go-cms-rewrite/internal/adapters/graphql"
	httpstaticadapter "github.com/RevoTale/go-cms-rewrite/internal/adapters/httpstatic"
	"github.com/RevoTale/go-cms-rewrite/internal/adapters/i18n"
	"github.com/RevoTale/go-cms-rewrite/internal/adapters/jobs"
	"github.com/RevoTale/go-cms-rewrite/internal/adapters/migrations"
	"github.com/RevoTale/go-cms-rewrite/internal/adapters/storage"
	"github.com/RevoTale/go-cms-rewrite/internal/domain"
	"github.com/RevoTale/go-cms-rewrite/internal/domain/authors"
	"github.com/RevoTale/go-cms-rewrite/internal/domain/micro_posts"
	"github.com/RevoTale/go-cms-rewrite/internal/domain/tags"
	"github.com/RevoTale/go-cms-rewrite/internal/domain/users"
	appgraphql "github.com/RevoTale/go-cms-rewrite/internal/graphql"
	core "github.com/RevoTale/humming-cms/runtime"
)

func BuildRegistry() (core.Registry, error) {
	domainServices := domain.Services{
		Users: users.NewService(users.NewMemoryRepository([]users.User{
			{ID: "u1", Email: "admin@local", Name: "Admin"},
		})),
		Authors: authors.NewService(authors.NewMemoryRepository([]authors.Author{
			{ID: "a1", Slug: "admin", Name: "Admin"},
		})),
		Tags: tags.NewService(tags.NewMemoryRepository([]tags.Tag{
			{ID: "t1", Name: "go", Title: "Go"},
			{ID: "t2", Name: "cms", Title: "CMS"},
		})),
		MicroPosts: micro_posts.NewService(micro_posts.NewMemoryRepository(map[string][]micro_posts.MicroPost{
			"en-US": {
				{ID: "p1", Slug: "hello-world", Title: "Hello World", Content: "First post", Status: "published"},
			},
		})),
	}

	graphResolver := appgraphql.NewResolver(domainServices)

	registry := core.Registry{
		Auth:        auth.NewPassthrough(),
		Caps:        capabilities.NewAllowAll(),
		GraphQL:     graphadapter.NewServer(graphResolver),
		DB:          db.NewNoop(),
		Migrations:  migrations.NewNoop(),
		Storage:     storage.NewNoop(),
		Jobs:        jobs.NewNoop(),
		I18N:        i18n.NewStatic([]string{"en-US", "uk-UA", "de-DE", "hi-IN", "ja-JP", "ru-RU", "fr-FR", "es-ES"}),
		StaticFiles: httpstaticadapter.New(),
	}
	if err := registry.Validate(); err != nil {
		return core.Registry{}, fmt.Errorf("invalid runtime registry: %w", err)
	}
	return registry, nil
}
