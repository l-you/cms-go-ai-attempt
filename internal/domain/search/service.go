package search

import "context"

type Result struct {
	Kind  string
	ID    string
	Title string
}

type Service interface {
	Query(ctx context.Context, locale string, input string, limit int) ([]Result, error)
}
