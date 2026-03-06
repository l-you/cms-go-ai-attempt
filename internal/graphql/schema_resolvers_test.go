package graphql

import (
	"context"
	"testing"

	"github.com/RevoTale/go-cms-rewrite/internal/domain"
	"github.com/RevoTale/go-cms-rewrite/internal/domain/authors"
	"github.com/RevoTale/go-cms-rewrite/internal/domain/micro_posts"
	"github.com/RevoTale/go-cms-rewrite/internal/domain/tags"
	"github.com/RevoTale/go-cms-rewrite/internal/domain/users"
	"github.com/stretchr/testify/require"
)

func TestHealth(t *testing.T) {
	t.Helper()

	resolver := NewResolver(domain.Services{})
	got, err := resolver.Query().Health(context.Background())
	require.NoError(t, err)
	require.Equal(t, "ok", got)
}

func TestUser(t *testing.T) {
	t.Helper()

	services := domain.Services{
		Users: users.NewService(users.NewMemoryRepository([]users.User{
			{ID: "u1", Email: "admin@local", Name: "Admin"},
		})),
	}
	resolver := NewResolver(services)

	got, err := resolver.Query().User(context.Background(), "u1")
	require.NoError(t, err)
	require.NotNil(t, got)
	require.Equal(t, "u1", got.ID)
}

func TestAvailableTagsByMicroPostType(t *testing.T) {
	t.Helper()

	services := domain.Services{
		Tags: tags.NewService(tags.NewMemoryRepository([]tags.Tag{
			{ID: "t1", Name: "go", Title: "Go"},
			{ID: "t2", Name: "cms", Title: "CMS"},
		})),
	}
	resolver := NewResolver(services)

	got, err := resolver.Query().AvailableTagsByMicroPostType(context.Background(), "en-US", nil)
	require.NoError(t, err)
	require.Len(t, got, 2)
}

func TestMicroPostBySlug(t *testing.T) {
	t.Helper()

	services := domain.Services{
		MicroPosts: micro_posts.NewService(micro_posts.NewMemoryRepository(map[string][]micro_posts.MicroPost{
			"en-US": {
				{ID: "p1", Slug: "hello", Title: "Hello", Content: "World", Status: "published"},
			},
		})),
		Authors: authors.NewService(authors.NewMemoryRepository(nil)),
	}
	resolver := NewResolver(services)

	got, err := resolver.Query().MicroPostBySlug(context.Background(), "en-US", "hello")
	require.NoError(t, err)
	require.NotNil(t, got)
	require.Equal(t, "hello", got.Slug)
}
