package authors

import (
	"context"
	"database/sql"

	"github.com/RevoTale/go-cms-rewrite/internal/db/queries"
	"github.com/uptrace/bun"
)

type Repository interface {
	GetBySlug(ctx context.Context, slug string) (*Author, error)
}

type repository struct {
	db *bun.DB
}

func NewRepository(db *bun.DB) Repository {
	return &repository{db: db}
}

func (r *repository) GetBySlug(ctx context.Context, slug string) (*Author, error) {
	var row Author
	err := r.db.NewRaw(queries.AuthorsGetBySlug, slug).Scan(ctx, &row)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &row, nil
}
