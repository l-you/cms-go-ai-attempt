package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/identity"
)

var errProvisionStore = errors.New("invalid provision storage configuration or row")

var _ application.ProvisionStore = (*ProvisionStore)(nil)

// ProvisionStore owns local acceptance transactions on the bounded API pool.
type ProvisionStore struct{ pool *pgxpool.Pool }

// NewProvisionStore shares the API pool, never a worker or private provider connection.
func NewProvisionStore(pool *pgxpool.Pool) *ProvisionStore {
	return &ProvisionStore{pool: pool}
}

// TransactProvision commits only callback success; commit errors remain indeterminate failures.
func (store *ProvisionStore) TransactProvision(
	ctx context.Context, work func(application.ProvisionTransaction) error,
) error {
	if store == nil || store.pool == nil || ctx == nil || work == nil {
		return errProvisionStore
	}

	return transactOwnerCommand(ctx, store.pool, func(queries *sqlgen.Queries) error {
		return work(&provisionTransaction{queries: queries})
	})
}

type provisionTransaction struct{ queries *sqlgen.Queries }

func (transaction *provisionTransaction) LockActor(
	ctx context.Context, actor identifier.ID,
) (identity.User, bool, error) {
	return lockOwnerCommandUser(ctx, transaction.queries, actor)
}

func lockOwnerCommandUser(
	ctx context.Context, queries *sqlgen.Queries, actor identifier.ID,
) (identity.User, bool, error) {
	if !actor.IsV7() {
		return identity.User{}, false, errOwnerTransaction
	}

	row, err := queries.LockProvisionActor(ctx, pgtype.UUID{Bytes: actor.Bytes(), Valid: true})
	if errors.Is(err, pgx.ErrNoRows) {
		return identity.User{}, false, nil
	}

	if err != nil {
		return identity.User{}, false, fmt.Errorf("lock owner command user: %w", connectionError{cause: err})
	}

	user, err := mapUser(sqlgen.FindUserByIdentityRow(row))
	if err != nil {
		return identity.User{}, false, err
	}

	return user, true, nil
}
