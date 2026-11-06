package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/identity"
)

var errAuthorSharedStore = errors.New("invalid shared author storage or receipt")

// AuthorSharedStore owns shared profile transactions on the restricted API pool.
type AuthorSharedStore struct{ pool *pgxpool.Pool }

// NewAuthorSharedStore binds shared author writes to the API pool.
func NewAuthorSharedStore(pool *pgxpool.Pool) *AuthorSharedStore {
	return &AuthorSharedStore{pool: pool}
}

// TransactAuthorShared returns success only after the bounded PostgreSQL transaction commits.
func (store *AuthorSharedStore) TransactAuthorShared(
	ctx context.Context, work func(application.AuthorSharedTransaction) error,
) error {
	if store == nil || store.pool == nil || ctx == nil || work == nil {
		return errAuthorSharedStore
	}

	return transactLocalCommand(ctx, store.pool, func(queries *sqlgen.Queries) error {
		return work(&authorSharedTransaction{queries: queries})
	})
}

type authorSharedTransaction struct{ queries *sqlgen.Queries }

func (transaction *authorSharedTransaction) LockActor(
	ctx context.Context, actor identifier.ID,
) (identity.User, bool, error) {
	return lockLocalCommandUser(ctx, transaction.queries, actor)
}

func (transaction *authorSharedTransaction) FindAuthorSharedReceipt(
	ctx context.Context, actor, commandID identifier.ID,
) (application.AuthorSharedReceipt, [32]byte, bool, error) {
	row, err := transaction.queries.ReadAuthorSharedReceipt(ctx, sqlgen.ReadAuthorSharedReceiptParams{
		ActorID: authorSQLUUID(actor), CommandID: authorSQLUUID(commandID),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		var absent application.AuthorSharedReceipt

		return absent, [32]byte{}, false, nil
	}

	if err != nil {
		return application.AuthorSharedReceipt{}, [32]byte{}, false,
			fmt.Errorf("read shared author receipt: %w", connectionError{cause: err})
	}

	authorID, err := identifier.FromBytes(row.AuthorID.Bytes)
	if err != nil || !row.AuthorID.Valid || !authorID.IsV7() || len(row.RequestHash) != 32 {
		return application.AuthorSharedReceipt{}, [32]byte{}, false, errAuthorSharedStore
	}

	head, err := authorReadHead(row.RevisionID, row.RowVersion)
	if err != nil {
		return application.AuthorSharedReceipt{}, [32]byte{}, false, err
	}

	receipt := application.AuthorSharedReceipt{
		AuthorID: authorID, State: application.AuthorSharedState{Head: head, Retired: row.Retired},
	}

	return receipt, [32]byte(row.RequestHash), true, nil
}

func (transaction *authorSharedTransaction) LockAuthorShared(
	ctx context.Context, authorID identifier.ID,
) (application.AuthorSharedState, bool, error) {
	row, err := transaction.queries.LockAuthorForSharedWrite(ctx, authorSQLUUID(authorID))
	if errors.Is(err, pgx.ErrNoRows) {
		var absent application.AuthorSharedState

		return absent, false, nil
	}

	if err != nil {
		return application.AuthorSharedState{}, false, fmt.Errorf("lock shared author: %w", connectionError{cause: err})
	}

	head, err := authorReadHead(row.CurrentRevisionID, row.RowVersion)

	return application.AuthorSharedState{Head: head, Retired: row.Retired}, err == nil, err
}
