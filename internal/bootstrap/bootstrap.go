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
	core "github.com/RevoTale/humming-cms/runtime"
)

func BuildRegistry() (core.Registry, error) {
	registry := core.Registry{
		Auth:        auth.NewPassthrough(),
		Caps:        capabilities.NewAllowAll(),
		GraphQL:     graphadapter.NewStatic(),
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
