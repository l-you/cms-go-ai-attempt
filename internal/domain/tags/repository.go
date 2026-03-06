package tags

import (
	"context"

	"github.com/RevoTale/go-cms-rewrite/internal/db/queries"
	"github.com/uptrace/bun"
)

type Repository interface {
	ListAvailableByPostType(ctx context.Context, locale string, postType string) ([]Tag, error)
}

type repository struct {
	db *bun.DB
}

func NewRepository(db *bun.DB) Repository {
	return &repository{db: db}
}

func (r *repository) ListAvailableByPostType(ctx context.Context, locale string, postType string) ([]Tag, error) {
	rows := make([]Tag, 0)
	err := r.db.NewRaw(queries.TagsListAvailableByPostType, locale, locale, postType, postType).Scan(ctx, &rows)
	if err != nil {
		return nil, err
	}
	return rows, nil
}
