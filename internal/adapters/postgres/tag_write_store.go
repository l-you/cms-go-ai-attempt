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
	"github.com/RevoTale/cms-go/internal/core/identity"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

var errTagWriteStore = errors.New("invalid tag write storage or receipt")

// TagWriteStore owns all scoped tag command transactions on the restricted API pool.
type TagWriteStore struct{ pool *pgxpool.Pool }

// NewTagWriteStore binds tag commands to an existing API pool.
func NewTagWriteStore(pool *pgxpool.Pool) *TagWriteStore { return &TagWriteStore{pool: pool} }

// TransactTagWrite reports success only after the bounded local transaction commits.
func (store *TagWriteStore) TransactTagWrite(
	ctx context.Context, work func(application.TagWriteTransaction) error,
) error {
	if store == nil || store.pool == nil || ctx == nil || work == nil {
		return errTagWriteStore
	}

	return transactLocalCommand(ctx, store.pool, func(queries *sqlgen.Queries) error {
		return work(&tagWriteTransaction{queries: queries})
	})
}

type tagWriteTransaction struct{ queries *sqlgen.Queries }

func (transaction *tagWriteTransaction) LockActor(
	ctx context.Context, actor identifier.ID,
) (identity.User, bool, error) {
	return lockLocalCommandUser(ctx, transaction.queries, actor)
}

func (transaction *tagWriteTransaction) FindTagWriteReceipt(
	ctx context.Context, actor, commandID identifier.ID,
) (application.TagWriteReceipt, [sha256.Size]byte, bool, error) {
	row, err := transaction.queries.ReadTagWriteReceipt(ctx, sqlgen.ReadTagWriteReceiptParams{
		ActorID: authorSQLUUID(actor), CommandID: authorSQLUUID(commandID),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		var absent application.TagWriteReceipt

		return absent, [sha256.Size]byte{}, false, nil
	}

	if err != nil {
		return application.TagWriteReceipt{}, [sha256.Size]byte{}, false,
			fmt.Errorf("read tag write receipt: %w", connectionError{cause: err})
	}

	tagID, err := identifier.FromBytes(row.TagID.Bytes)
	if err != nil || !row.TagID.Valid || !tagID.IsV7() || len(row.RequestHash) != sha256.Size {
		return application.TagWriteReceipt{}, [sha256.Size]byte{}, false, errTagWriteStore
	}

	code := locale.Code("")
	if row.Locale != "" {
		code, err = locale.Parse(row.Locale)
		if err != nil {
			return application.TagWriteReceipt{}, [sha256.Size]byte{}, false, errTagWriteStore
		}
	}

	head, err := authorReadHead(row.RevisionID, row.RowVersion)
	receipt := application.TagWriteReceipt{
		TagID: tagID, Locale: code, State: application.TagWriteState{Head: head, Retired: row.Retired},
	}

	return receipt, [sha256.Size]byte(row.RequestHash), err == nil, err
}

func (transaction *tagWriteTransaction) LockTagWrite(
	ctx context.Context, tagID identifier.ID, code locale.Code,
) (application.TagWriteState, bool, error) {
	row, err := transaction.queries.LockTagForWrite(ctx, authorSQLUUID(tagID))
	if errors.Is(err, pgx.ErrNoRows) {
		return application.TagWriteState{}, false, application.ErrTagWriteNotFound
	}

	if err != nil {
		return application.TagWriteState{}, false, fmt.Errorf("lock tag write: %w", connectionError{cause: err})
	}

	head, err := authorReadHead(row.CurrentRevisionID, row.RowVersion)
	if err != nil {
		return application.TagWriteState{}, false, err
	}

	if code == "" {
		return application.TagWriteState{Head: head, Retired: row.Retired}, true, nil
	}

	return transaction.readTagLocaleHead(ctx, tagID, code, row.Retired)
}

func (transaction *tagWriteTransaction) readTagLocaleHead(
	ctx context.Context, tagID identifier.ID, code locale.Code, retired bool,
) (application.TagWriteState, bool, error) {
	var absent application.MetadataHead

	state := application.TagWriteState{Head: absent, Retired: retired}

	row, err := transaction.queries.ReadTagLocaleHead(ctx, sqlgen.ReadTagLocaleHeadParams{
		TagID: authorSQLUUID(tagID), Locale: string(code),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return state, false, nil
	}

	if err != nil {
		return state, false, fmt.Errorf("read tag locale head: %w", connectionError{cause: err})
	}

	state.Head, err = authorReadHead(row.CurrentRevisionID, row.RowVersion)

	return state, err == nil, err
}
