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

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) FindBySlug(ctx context.Context, locale string, slug string) (*MicroPost, error) {
	return s.repo.GetBySlug(ctx, locale, slug)
}

func (s *service) Publish(ctx context.Context, postID string) error {
	return s.repo.Publish(ctx, postID)
}
