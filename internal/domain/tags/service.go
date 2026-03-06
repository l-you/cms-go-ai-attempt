package tags

import "context"

type Tag struct {
	ID    string
	Name  string
	Title string
}

type Service interface {
	ListAvailable(ctx context.Context, locale string, postType string) ([]Tag, error)
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) ListAvailable(ctx context.Context, locale string, postType string) ([]Tag, error) {
	return s.repo.ListAvailableByPostType(ctx, locale, postType)
}
