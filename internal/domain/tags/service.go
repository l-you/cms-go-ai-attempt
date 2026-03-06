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
