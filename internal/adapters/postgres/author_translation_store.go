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
	"github.com/RevoTale/cms-go/internal/core/locale"
)

var errAuthorTranslationStore = errors.New("invalid author translation storage or receipt")

// AuthorTranslationStore owns localized editorial writes on the restricted API pool.
type AuthorTranslationStore struct{ pool *pgxpool.Pool }

// NewAuthorTranslationStore binds author translation writes to the API connection pool.
func NewAuthorTranslationStore(pool *pgxpool.Pool) *AuthorTranslationStore {
	return &AuthorTranslationStore{pool: pool}
}

// TransactAuthorTranslation returns success only after a bounded PostgreSQL commit.
func (store *AuthorTranslationStore) TransactAuthorTranslation(
	ctx context.Context, work func(application.AuthorTranslationTransaction) error,
) error {
	if store == nil || store.pool == nil || ctx == nil || work == nil {
		return errAuthorTranslationStore
	}

	return transactLocalCommand(ctx, store.pool, func(queries *sqlgen.Queries) error {
		return work(&authorTranslationTransaction{queries: queries})
	})
}

type authorTranslationTransaction struct{ queries *sqlgen.Queries }

func (transaction *authorTranslationTransaction) LockActor(
	ctx context.Context, actor identifier.ID,
) (identity.User, bool, error) {
	return lockLocalCommandUser(ctx, transaction.queries, actor)
}

func (transaction *authorTranslationTransaction) FindAuthorTranslationReceipt(
	ctx context.Context, actor, commandID identifier.ID,
) (application.AuthorTranslationReceipt, [32]byte, bool, error) {
	row, err := transaction.queries.ReadAuthorTranslationReceipt(ctx, sqlgen.ReadAuthorTranslationReceiptParams{
		ActorID: authorSQLUUID(actor), CommandID: authorSQLUUID(commandID),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		var absent application.AuthorTranslationReceipt

		return absent, [32]byte{}, false, nil
	}

	if err != nil {
		return application.AuthorTranslationReceipt{}, [32]byte{}, false, fmt.Errorf(
			"read author translation receipt: %w", connectionError{cause: err})
	}

	return decodeAuthorTranslationReceipt(row)
}

func decodeAuthorTranslationReceipt(
	row sqlgen.ReadAuthorTranslationReceiptRow,
) (application.AuthorTranslationReceipt, [32]byte, bool, error) {
	authorID, err := identifier.FromBytes(row.AuthorID.Bytes)
	if err != nil || !row.AuthorID.Valid || !authorID.IsV7() || len(row.RequestHash) != 32 {
		return application.AuthorTranslationReceipt{}, [32]byte{}, false, errAuthorTranslationStore
	}

	code, err := locale.Parse(row.Locale)
	if err != nil {
		return application.AuthorTranslationReceipt{}, [32]byte{}, false, errAuthorTranslationStore
	}

	head, err := authorReadHead(row.RevisionID, row.RowVersion)
	if err != nil {
		return application.AuthorTranslationReceipt{}, [32]byte{}, false, err
	}

	receipt := application.AuthorTranslationReceipt{AuthorID: authorID, Locale: code, Head: head}

	return receipt, [32]byte(row.RequestHash), true, nil
}

func (transaction *authorTranslationTransaction) LockAuthorTranslation(
	ctx context.Context, authorID identifier.ID, code locale.Code,
) (application.AuthorHead, bool, error) {
	var absent application.AuthorHead

	_, err := transaction.queries.LockAuthorForTranslationWrite(ctx, authorSQLUUID(authorID))
	if errors.Is(err, pgx.ErrNoRows) {
		return absent, false, application.ErrAuthorTranslationNotFound
	}

	if err != nil {
		return absent, false, fmt.Errorf("lock author root: %w", connectionError{cause: err})
	}

	row, err := transaction.queries.ReadAuthorTranslationHead(ctx, sqlgen.ReadAuthorTranslationHeadParams{
		AuthorID: authorSQLUUID(authorID), Locale: string(code),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return absent, false, nil
	}

	if err != nil {
		return absent, false, fmt.Errorf("read locked author translation: %w", connectionError{cause: err})
	}

	head, err := authorReadHead(row.CurrentRevisionID, row.RowVersion)

	return head, err == nil, err
}
