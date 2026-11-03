package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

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
) (result error) {
	if store == nil || store.pool == nil || ctx == nil || work == nil {
		return errProvisionStore
	}

	if _, bounded := ctx.Deadline(); !bounded {
		return errProvisionStore
	}

	transaction, err := store.pool.BeginTx(ctx, pgx.TxOptions{
		IsoLevel: pgx.ReadCommitted, AccessMode: pgx.ReadWrite, DeferrableMode: pgx.NotDeferrable,
		BeginQuery: "", CommitQuery: "",
	})
	if err != nil {
		return fmt.Errorf("begin provision: %w", connectionError{cause: err})
	}

	defer func() { result = rollbackProvision(ctx, transaction, result) }()

	err = work(&provisionTransaction{queries: sqlgen.New(transaction)})
	if err != nil {
		return err
	}

	err = ctx.Err()
	if err != nil {
		return fmt.Errorf("cancel provision: %w", connectionError{cause: err})
	}

	err = transaction.Commit(ctx)
	if err != nil {
		return fmt.Errorf("commit provision: %w", connectionError{cause: err})
	}

	return nil
}

func rollbackProvision(ctx context.Context, transaction pgx.Tx, result error) error {
	cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Second)
	defer cancel()

	err := transaction.Rollback(cleanup)
	if err != nil && !errors.Is(err, pgx.ErrTxClosed) {
		return errors.Join(result, connectionError{cause: err})
	}

	return result
}

type provisionTransaction struct{ queries *sqlgen.Queries }

func (transaction *provisionTransaction) LockActor(
	ctx context.Context, actor identifier.ID,
) (identity.User, bool, error) {
	if !actor.IsV7() {
		return identity.User{}, false, errProvisionStore
	}

	row, err := transaction.queries.LockProvisionActor(ctx, pgtype.UUID{Bytes: actor.Bytes(), Valid: true})
	if errors.Is(err, pgx.ErrNoRows) {
		return identity.User{}, false, nil
	}

	if err != nil {
		return identity.User{}, false, fmt.Errorf("lock provision actor: %w", connectionError{cause: err})
	}

	user, err := mapUser(sqlgen.FindUserByIdentityRow(row))
	if err != nil {
		return identity.User{}, false, err
	}

	return user, true, nil
}
