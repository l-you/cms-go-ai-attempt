package postgres

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
)

var errPostUnpublishStore = errors.New("invalid post unpublish store or receipt")

// PostUnpublishStore binds locale withdrawal writes to the restricted API pool.
type PostUnpublishStore struct{ pool *pgxpool.Pool }

// NewPostUnpublishStore binds the locale withdrawal transaction adapter.
func NewPostUnpublishStore(pool *pgxpool.Pool) *PostUnpublishStore {
	return &PostUnpublishStore{pool: pool}
}

// TransactPostUnpublish reports success after persistence commits.
func (store *PostUnpublishStore) TransactPostUnpublish(
	ctx context.Context, work func(application.PostUnpublishTransaction) error,
) error {
	if store == nil || store.pool == nil || ctx == nil || work == nil {
		return errPostUnpublishStore
	}

	return transactLocalCommand(ctx, store.pool, func(queries *sqlgen.Queries) error {
		return work(&postUnpublishTransaction{postDraftTransaction{queries: queries}})
	})
}

type postUnpublishTransaction struct{ postDraftTransaction }

func (transaction *postUnpublishTransaction) FindPostUnpublish(
	ctx context.Context, actor, commandID identifier.ID,
) (application.PostUnpublishReceipt, [32]byte, bool, error) {
	row, err := transaction.queries.ReadPostUnpublishReceipt(ctx, sqlgen.ReadPostUnpublishReceiptParams{
		ActorID: authorSQLUUID(actor), CommandID: authorSQLUUID(commandID),
	})

	var absent application.PostUnpublishReceipt

	if errors.Is(err, pgx.ErrNoRows) {
		return absent, [32]byte{}, false, nil
	}

	if err != nil {
		return absent, [32]byte{}, false, fmt.Errorf("read unpublish receipt: %w", connectionError{cause: err})
	}

	if len(row.RequestHash) != sha256.Size {
		return absent, [32]byte{}, false, errPostUnpublishStore
	}

	receipt, err := postPublishReceipt(
		row.PostID, row.SharedRevisionID, row.LocaleRevisionID, row.Locale, row.FirstPublishedAt,
	)

	return application.PostUnpublishReceipt(receipt), [32]byte(row.RequestHash), err == nil, err
}
