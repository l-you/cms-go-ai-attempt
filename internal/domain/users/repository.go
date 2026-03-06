package users

import (
	"context"
	"database/sql"

	"github.com/uptrace/bun"
)

const getByIDSQL = `
SELECT id, email, name
FROM users
WHERE id = ?
LIMIT 1
`

type Repository interface {
	GetByID(ctx context.Context, id string) (*User, error)
}

type repository struct {
	db *bun.DB
}

func NewRepository(db *bun.DB) Repository {
	return &repository{db: db}
}

func (r *repository) GetByID(ctx context.Context, id string) (*User, error) {
	var row User
	err := r.db.NewRaw(getByIDSQL, id).Scan(ctx, &row)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &row, nil
}
