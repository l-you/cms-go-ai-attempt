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

var errAuthorCreationStore = errors.New("invalid author creation storage configuration or receipt")

var _ application.AuthorCreationStore = (*AuthorCreationStore)(nil)

// AuthorCreationStore owns author acceptance on the bounded API connection pool.
type AuthorCreationStore struct{ pool *pgxpool.Pool }

// NewAuthorCreationStore shares the restricted API pool.
func NewAuthorCreationStore(pool *pgxpool.Pool) *AuthorCreationStore {
	return &AuthorCreationStore{pool: pool}
}

// TransactAuthorCreation reports success only after the local transaction commits.
func (store *AuthorCreationStore) TransactAuthorCreation(
	ctx context.Context, work func(application.AuthorCreationTransaction) error,
) error {
	if store == nil || store.pool == nil || ctx == nil || work == nil {
		return errAuthorCreationStore
	}

	return transactLocalCommand(ctx, store.pool, func(queries *sqlgen.Queries) error {
		return work(&authorCreationTransaction{queries: queries})
	})
}

type authorCreationTransaction struct{ queries *sqlgen.Queries }

func (transaction *authorCreationTransaction) LockActor(
	ctx context.Context, actor identifier.ID,
) (identity.User, bool, error) {
	return lockLocalCommandUser(ctx, transaction.queries, actor)
}

func (transaction *authorCreationTransaction) FindAuthorCreation(
	ctx context.Context, actor, commandID identifier.ID,
) (application.AuthorCreationReceipt, [32]byte, bool, error) {
	row, err := transaction.queries.ReadAuthorCreationReceipt(ctx, sqlgen.ReadAuthorCreationReceiptParams{
		ActorID: authorSQLUUID(actor), CommandID: authorSQLUUID(commandID),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		var receipt application.AuthorCreationReceipt

		return receipt, [32]byte{}, false, nil
	}

	if err != nil {
		return application.AuthorCreationReceipt{}, [32]byte{}, false,
			fmt.Errorf("read author creation receipt: %w", connectionError{cause: err})
	}

	var fingerprint [32]byte

	if len(row.RequestHash) != len(fingerprint) {
		return application.AuthorCreationReceipt{}, fingerprint, false, errAuthorCreationStore
	}

	copy(fingerprint[:], row.RequestHash)

	receipt, err := authorCreationReceipt(row.ResultAuthorID,
		row.ResultAuthorGlobalRevisionID, row.ResultAuthorLocaleRevisionID)

	return receipt, fingerprint, err == nil, err
}

func authorCreationReceipt(author, shared, localized pgtype.UUID) (application.AuthorCreationReceipt, error) {
	var receipt application.AuthorCreationReceipt

	values := [3]pgtype.UUID{author, shared, localized}
	for index, target := range []*identifier.ID{&receipt.AuthorID, &receipt.GlobalRevisionID, &receipt.LocaleRevisionID} {
		value := values[index]

		id, err := identifier.FromBytes(value.Bytes)
		if err != nil || !value.Valid || !id.IsV7() {
			return application.AuthorCreationReceipt{}, errAuthorCreationStore
		}

		*target = id
	}

	return receipt, nil
}

func authorSQLUUID(id identifier.ID) pgtype.UUID {
	return pgtype.UUID{Bytes: id.Bytes(), Valid: id.Valid()}
}
