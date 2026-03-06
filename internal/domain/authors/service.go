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
