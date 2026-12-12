package postgres

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

var errPostRestoreStore = errors.New("invalid post restore store or receipt")

// PostRestoreStore binds restore transactions to the restricted API pool.
type PostRestoreStore struct{ pool *pgxpool.Pool }

// NewPostRestoreStore binds the restore transaction adapter.
func NewPostRestoreStore(pool *pgxpool.Pool) *PostRestoreStore { return &PostRestoreStore{pool: pool} }

// TransactPostRestore reports success after the restore transaction commits.
func (store *PostRestoreStore) TransactPostRestore(
	ctx context.Context, work func(application.PostRestoreTransaction) error,
) error {
	if store == nil || store.pool == nil || ctx == nil || work == nil {
		return errPostRestoreStore
	}

	err := transactLocalCommand(ctx, store.pool, func(queries *sqlgen.Queries) error {
		return work(&postRestoreTransaction{postDraftTransaction{queries: queries}})
	})

	failure, ok := errors.AsType[*pgconn.PgError](err)
	if ok && failure.Code == "23505" && failure.ConstraintName == "post_changes_command_once" {
		return application.ErrCommandConflict
	}

	return postSlugFailure(err)
}

type postRestoreTransaction struct{ postDraftTransaction }

func (transaction *postRestoreTransaction) FindPostRestore(
	ctx context.Context, actor, commandID identifier.ID,
) (application.PostRestoreReceipt, [32]byte, bool, error) {
	row, err := transaction.queries.ReadPostRestoreReceipt(ctx, sqlgen.ReadPostRestoreReceiptParams{
		ActorID: authorSQLUUID(actor), CommandID: authorSQLUUID(commandID),
	})

	var absent application.PostRestoreReceipt

	if errors.Is(err, pgx.ErrNoRows) {
		return absent, [32]byte{}, false, nil
	}

	if err != nil {
		return absent, [32]byte{}, false, fmt.Errorf("read restore receipt: %w", connectionError{cause: err})
	}

	if len(row.RequestHash) != sha256.Size {
		return absent, [32]byte{}, false, errPostRestoreStore
	}

	receipt, err := decodePostRestoreReceipt(row)

	return receipt, [32]byte(row.RequestHash), err == nil, err
}

func decodePostRestoreReceipt(row sqlgen.ReadPostRestoreReceiptRow) (application.PostRestoreReceipt, error) {
	var code locale.Code

	revision, source := row.SharedRevisionID, row.SharedSourceRevisionID

	if row.Locale.Valid {
		parsed, err := locale.Parse(row.Locale.String)
		if err != nil {
			return application.PostRestoreReceipt{}, errPostRestoreStore
		}

		code, revision, source = parsed, row.LocaleRevisionID, row.LocaleSourceRevisionID
	}

	postID, _ := identifier.FromBytes(row.PostID.Bytes)
	sourceID, _ := identifier.FromBytes(source.Bytes)

	if !row.PostID.Valid || !source.Valid || !postID.IsV7() || !sourceID.IsV7() {
		return application.PostRestoreReceipt{}, errPostRestoreStore
	}

	head, err := authorReadHead(revision, row.Sequence)
	if err != nil {
		return application.PostRestoreReceipt{}, err
	}

	return application.PostRestoreReceipt{PostID: postID, Locale: code, SourceRevisionID: sourceID, Head: head}, nil
}
