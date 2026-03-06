package authors

import "context"

type Author struct {
	ID   string
	Slug string
	Name string
}

type Service interface {
	FindBySlug(ctx context.Context, slug string) (*Author, error)
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) FindBySlug(ctx context.Context, slug string) (*Author, error) {
	return s.repo.GetBySlug(ctx, slug)
}
