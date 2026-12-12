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
	"github.com/RevoTale/cms-go/internal/core/identity"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

var errExternalLinkRestoreStore = errors.New("invalid external link restore storage or receipt")

// ExternalLinkRestoreStore owns restore transactions on the restricted API pool.
type ExternalLinkRestoreStore struct{ pool *pgxpool.Pool }

// NewExternalLinkRestoreStore binds the restore writer to the API pool.
func NewExternalLinkRestoreStore(pool *pgxpool.Pool) *ExternalLinkRestoreStore {
	return &ExternalLinkRestoreStore{pool: pool}
}

// TransactExternalLinkRestore returns after PostgreSQL commits or rolls back.
func (store *ExternalLinkRestoreStore) TransactExternalLinkRestore(
	ctx context.Context, work func(application.ExternalLinkRestoreTransaction) error,
) error {
	if store == nil || store.pool == nil || ctx == nil || work == nil {
		return errExternalLinkRestoreStore
	}

	return transactLocalCommand(ctx, store.pool, func(queries *sqlgen.Queries) error {
		return work(&externalLinkRestoreTransaction{queries: queries})
	})
}

type externalLinkRestoreTransaction struct{ queries *sqlgen.Queries }

func (transaction *externalLinkRestoreTransaction) LockActor(
	ctx context.Context, actor identifier.ID,
) (identity.User, bool, error) {
	return lockLocalCommandUser(ctx, transaction.queries, actor)
}

func (transaction *externalLinkRestoreTransaction) FindExternalLinkRestore(
	ctx context.Context, actor, commandID identifier.ID,
) (application.ExternalLinkRestoreReceipt, [32]byte, bool, error) {
	row, err := transaction.queries.ReadExternalLinkRestoreReceipt(ctx, sqlgen.ReadExternalLinkRestoreReceiptParams{
		ActorID: authorSQLUUID(actor), CommandID: authorSQLUUID(commandID),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		var absent application.ExternalLinkRestoreReceipt

		return absent, [32]byte{}, false, nil
	}

	if err != nil {
		return application.ExternalLinkRestoreReceipt{}, [32]byte{}, false,
			fmt.Errorf("read link restore receipt: %w", connectionError{cause: err})
	}

	linkID, err := identifier.FromBytes(row.ExternalLinkID.Bytes)
	if err != nil || !row.ExternalLinkID.Valid || !linkID.IsV7() || len(row.RequestHash) != sha256.Size {
		return application.ExternalLinkRestoreReceipt{}, [32]byte{}, false, errExternalLinkRestoreStore
	}

	code, _ := locale.Parse(row.Locale)
	if string(code) != row.Locale {
		return application.ExternalLinkRestoreReceipt{}, [32]byte{}, false, errExternalLinkRestoreStore
	}

	receipt, err := linkRestoreReceipt(linkID, code, row.RevisionID, row.RowVersion, row.Retired)

	return receipt, [32]byte(row.RequestHash), err == nil, err
}

func (transaction *externalLinkRestoreTransaction) LockExternalLinkRestore(
	ctx context.Context, linkID identifier.ID, code locale.Code,
) (application.ExternalLinkRestoreState, bool, error) {
	key := authorSQLUUID(linkID)

	shared, err := transaction.queries.LockExternalLinkForRestore(ctx, key)
	if err != nil {
		return lockedLinkRestoreState(shared.CurrentRevisionID, shared.RowVersion, shared.Retired, err)
	}

	if code == "" {
		return lockedLinkRestoreState(shared.CurrentRevisionID, shared.RowVersion, shared.Retired, nil)
	}

	local, err := transaction.queries.ReadExternalLinkRestoreLocaleHead(ctx,
		sqlgen.ReadExternalLinkRestoreLocaleHeadParams{LinkID: key, Locale: string(code)})

	return lockedLinkRestoreState(local.CurrentRevisionID, local.RowVersion, shared.Retired, err)
}

func lockedLinkRestoreState(
	revision pgtype.UUID, version int64, retired bool, cause error,
) (application.ExternalLinkRestoreState, bool, error) {
	var state application.ExternalLinkRestoreState

	if errors.Is(cause, pgx.ErrNoRows) {
		return state, false, nil
	}

	if cause != nil {
		return state, false, fmt.Errorf("lock link restore: %w", connectionError{cause: cause})
	}

	head, err := authorReadHead(revision, version)

	return application.ExternalLinkRestoreState{Head: head, Retired: retired}, err == nil, err
}

func linkRestoreReceipt(
	linkID identifier.ID, code locale.Code, revision pgtype.UUID, version int64, retired bool,
) (application.ExternalLinkRestoreReceipt, error) {
	head, err := authorReadHead(revision, version)

	return application.ExternalLinkRestoreReceipt{
		LinkID: linkID, Locale: code, State: application.ExternalLinkRestoreState{Head: head, Retired: retired},
	}, err
}
