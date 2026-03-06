package domain

import (
	"github.com/RevoTale/go-cms-rewrite/internal/domain/authors"
	"github.com/RevoTale/go-cms-rewrite/internal/domain/image_generation"
	"github.com/RevoTale/go-cms-rewrite/internal/domain/jobs"
	"github.com/RevoTale/go-cms-rewrite/internal/domain/media"
	"github.com/RevoTale/go-cms-rewrite/internal/domain/micro_posts"
	"github.com/RevoTale/go-cms-rewrite/internal/domain/search"
	"github.com/RevoTale/go-cms-rewrite/internal/domain/tags"
	"github.com/RevoTale/go-cms-rewrite/internal/domain/translation"
	"github.com/RevoTale/go-cms-rewrite/internal/domain/users"
)

// Services groups namespaced, replaceable domain contracts.
type Services struct {
	Users           users.Service
	Authors         authors.Service
	Tags            tags.Service
	Media           media.Service
	MicroPosts      micro_posts.Service
	Search          search.Service
	Translation     translation.Service
	ImageGeneration image_generation.Service
	Jobs            jobs.Service
}
