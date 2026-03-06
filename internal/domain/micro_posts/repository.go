package micro_posts

import (
	"context"
	"database/sql"

	"github.com/RevoTale/go-cms-rewrite/internal/db/queries"
	"github.com/uptrace/bun"
)

type Repository interface {
	GetBySlug(ctx context.Context, locale string, slug string) (*MicroPost, error)
	Publish(ctx context.Context, postID string) error
}

type repository struct {
	db *bun.DB
}

func NewRepository(db *bun.DB) Repository {
	return &repository{db: db}
}

func (r *repository) GetBySlug(ctx context.Context, locale string, slug string) (*MicroPost, error) {
	var row MicroPost
	err := r.db.NewRaw(queries.MicroPostsGetBySlug, locale, slug).Scan(ctx, &row)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &row, nil
}

func (r *repository) Publish(ctx context.Context, postID string) error {
	_, err := r.db.NewRaw(queries.MicroPostsPublishByID, postID).Exec(ctx)
	return err
}
