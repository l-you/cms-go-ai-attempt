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
	"github.com/RevoTale/cms-go/internal/core/locale"
)

var errExternalLinkWriteStore = errors.New("invalid external link write store or receipt")

// ExternalLinkWriteStore owns write transactions on the restricted API pool.
type ExternalLinkWriteStore struct{ pool *pgxpool.Pool }

// NewExternalLinkWriteStore binds the writer to the API pool.
func NewExternalLinkWriteStore(pool *pgxpool.Pool) *ExternalLinkWriteStore {
	return &ExternalLinkWriteStore{pool: pool}
}

// TransactExternalLinkWrite publishes success only after PostgreSQL commits.
func (store *ExternalLinkWriteStore) TransactExternalLinkWrite(
	ctx context.Context, work func(application.ExternalLinkWriteTransaction) error,
) error {
	if store == nil || store.pool == nil || ctx == nil || work == nil {
		return errExternalLinkWriteStore
	}

	return transactLocalCommand(ctx, store.pool, func(queries *sqlgen.Queries) error {
		return work(&externalLinkWriteTransaction{externalLinkRestoreTransaction{queries: queries}})
	})
}

type externalLinkWriteTransaction struct{ externalLinkRestoreTransaction }

func (transaction *externalLinkWriteTransaction) FindExternalLinkWrite(
	ctx context.Context, actor, commandID identifier.ID,
) (application.ExternalLinkWriteReceipt, [32]byte, bool, error) {
	row, err := transaction.queries.ReadExternalLinkWriteReceipt(ctx, sqlgen.ReadExternalLinkWriteReceiptParams{
		ActorID: authorSQLUUID(actor), CommandID: authorSQLUUID(commandID),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		var absent application.ExternalLinkWriteReceipt

		return absent, [32]byte{}, false, nil
	}

	if err != nil {
		return application.ExternalLinkWriteReceipt{}, [32]byte{}, false,
			fmt.Errorf("read link write receipt: %w", connectionError{cause: err})
	}

	linkID, err := identifier.FromBytes(row.ExternalLinkID.Bytes)
	if err != nil || !row.ExternalLinkID.Valid || !linkID.IsV7() || len(row.RequestHash) != sha256.Size {
		return application.ExternalLinkWriteReceipt{}, [32]byte{}, false, errExternalLinkWriteStore
	}

	code, _ := locale.Parse(row.Locale)
	if string(code) != row.Locale {
		return application.ExternalLinkWriteReceipt{}, [32]byte{}, false, errExternalLinkWriteStore
	}

	head, err := authorReadHead(row.RevisionID, row.RowVersion)
	result := application.ExternalLinkWriteReceipt{LinkID: linkID, Locale: code, Head: head, Retired: row.Retired}

	return result, [32]byte(row.RequestHash), err == nil, err
}

func (transaction *externalLinkWriteTransaction) LockExternalLinkWrite(
	ctx context.Context, linkID identifier.ID, code locale.Code,
) (application.ExternalLinkWriteState, error) {
	shared, found, err := transaction.LockExternalLinkRestore(ctx, linkID, "")
	if err != nil {
		return application.ExternalLinkWriteState{}, err
	}

	if !found {
		return application.ExternalLinkWriteState{}, application.ErrExternalLinkWriteNotFound
	}

	if code == "" || shared.Retired {
		return application.ExternalLinkWriteState{
			Head: shared.Head, HasHead: true, Retired: shared.Retired, LocaleEnabled: true,
		}, nil
	}

	err = transaction.queries.LockExternalLinkWriteLocales(ctx)
	if err != nil {
		return application.ExternalLinkWriteState{}, fmt.Errorf("lock locale registry: %w", connectionError{cause: err})
	}

	enabled, err := transaction.queries.ExternalLinkWriteLocaleEnabled(ctx, string(code))
	if err != nil {
		return application.ExternalLinkWriteState{}, fmt.Errorf("read locale eligibility: %w", connectionError{cause: err})
	}

	row, err := transaction.queries.ReadExternalLinkRestoreLocaleHead(ctx,
		sqlgen.ReadExternalLinkRestoreLocaleHeadParams{LinkID: authorSQLUUID(linkID), Locale: string(code)})
	local, found, err := lockedLinkRestoreState(row.CurrentRevisionID, row.RowVersion, false, err)

	return application.ExternalLinkWriteState{
		Head: local.Head, HasHead: found, Retired: false, LocaleEnabled: enabled,
	}, err
}
