package postgres

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

// PostCreationStore owns creation transactions on the API pool.
type PostCreationStore struct{ pool *pgxpool.Pool }

// NewPostCreationStore binds post creation to the restricted API pool.
func NewPostCreationStore(pool *pgxpool.Pool) *PostCreationStore {
	return &PostCreationStore{pool: pool}
}

// TransactPostCreation completes the transaction before returning success.
func (store *PostCreationStore) TransactPostCreation(
	ctx context.Context, work func(application.PostCreationTransaction) error,
) error {
	if store == nil || store.pool == nil || ctx == nil || work == nil {
		return errPostDraftStore
	}

	err := transactLocalCommand(ctx, store.pool, func(queries *sqlgen.Queries) error {
		return work(&postCreationTransaction{postDraftTransaction{queries: queries}})
	})

	return postSlugFailure(err)
}

type postCreationTransaction struct{ postDraftTransaction }

func (transaction *postCreationTransaction) FindPostCreation(
	ctx context.Context, actor, commandID identifier.ID,
) (application.PostCreationReceipt, [32]byte, bool, error) {
	var absent application.PostCreationReceipt

	row, err := transaction.queries.ReadPostCreationReceipt(ctx, sqlgen.ReadPostCreationReceiptParams{
		ActorID: authorSQLUUID(actor), CommandID: authorSQLUUID(commandID),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return absent, [32]byte{}, false, nil
	}

	if err != nil {
		return absent, [32]byte{}, false, fmt.Errorf("read creation receipt: %w", connectionError{cause: err})
	}

	if len(row.RequestHash) != sha256.Size {
		return absent, [32]byte{}, false, errPostDraftStore
	}

	receipt, err := decodePostCreationReceipt(row.PostID, row.GlobalRevisionID, row.RevisionID, row.Locale)

	return receipt, [32]byte(row.RequestHash), err == nil, err
}

func decodePostCreationReceipt(
	post, shared, localized pgtype.UUID, code string,
) (application.PostCreationReceipt, error) {
	ids, err := decodeEditorialCreationIDs(post, shared, localized)
	if err != nil {
		return application.PostCreationReceipt{}, err
	}

	parsed, err := locale.Parse(code)
	if err != nil {
		return application.PostCreationReceipt{}, errPostDraftStore
	}

	return application.PostCreationReceipt{
		PostID: ids[0], Locale: parsed, GlobalRevisionID: ids[1], RevisionID: ids[2],
	}, nil
}
