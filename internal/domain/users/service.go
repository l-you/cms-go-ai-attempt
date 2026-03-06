package users

import "context"

type Service interface {
	Find(ctx context.Context, id string) (*User, error)
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) Find(ctx context.Context, id string) (*User, error) {
	return s.repo.GetByID(ctx, id)
}
