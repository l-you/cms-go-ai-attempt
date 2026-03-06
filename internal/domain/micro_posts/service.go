package micro_posts

import "context"

type MicroPost struct {
	ID      string
	Slug    string
	Title   string
	Content string
	Status  string
}

type Service interface {
	FindBySlug(ctx context.Context, locale string, slug string) (*MicroPost, error)
	Publish(ctx context.Context, postID string) error
}
