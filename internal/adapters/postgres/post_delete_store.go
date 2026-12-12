package postgres

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/identifier"
)

var errPostDeleteStore = errors.New("invalid post delete store or receipt")

// PostDeleteStore binds a deletion to the restricted API pool.
type PostDeleteStore struct{ pool *pgxpool.Pool }

// NewPostDeleteStore binds the deletion transaction adapter.
func NewPostDeleteStore(pool *pgxpool.Pool) *PostDeleteStore { return &PostDeleteStore{pool: pool} }

// TransactPostDelete returns only after the database has accepted or rolled back the receipt.
func (store *PostDeleteStore) TransactPostDelete(
	ctx context.Context, work func(application.PostDeleteTransaction) error,
) error {
	if store == nil || store.pool == nil || ctx == nil || work == nil {
		return errPostDeleteStore
	}

	err := transactLocalCommand(ctx, store.pool, func(queries *sqlgen.Queries) error {
		return work(&postDeleteTransaction{postDraftTransaction{queries: queries}})
	})

	failure, found := errors.AsType[*pgconn.PgError](err)
	if found && failure.Code == "23001" && failure.ConstraintName == "translation_revision_links_live_post_target_fk" {
		return application.ErrPostDeleteReferenced
	}

	return err
}

type postDeleteTransaction struct{ postDraftTransaction }

func (transaction *postDeleteTransaction) FindPostDelete(
	ctx context.Context, actor, commandID identifier.ID,
) (application.PostDeleteReceipt, [32]byte, bool, error) {
	var absent application.PostDeleteReceipt

	row, err := transaction.queries.ReadPostDeleteReceipt(ctx, sqlgen.ReadPostDeleteReceiptParams{
		ActorID: authorSQLUUID(actor), CommandID: authorSQLUUID(commandID),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return absent, [32]byte{}, false, nil
	}

	if err != nil {
		return absent, [32]byte{}, false, fmt.Errorf("read deletion receipt: %w", connectionError{cause: err})
	}

	postID, err := optionalEditorID(row.PostID)
	if err != nil || len(row.RequestHash) != sha256.Size {
		return absent, [32]byte{}, false, errPostDeleteStore
	}

	receipt, err := decodePostDeleteReceipt(postID, row.DeletedAt)

	return receipt, [32]byte(row.RequestHash), err == nil, err
}

func (transaction *postDeleteTransaction) AcceptPostDelete(
	ctx context.Context, actor identifier.ID, audit application.AuditContext, command content.PostDelete,
	fingerprint [32]byte,
) (application.PostDeleteReceipt, error) {
	postID := authorSQLUUID(command.PostID())

	_, err := transaction.queries.LockLivePostForEditorialWrite(ctx, postID)
	if errors.Is(err, pgx.ErrNoRows) {
		return application.PostDeleteReceipt{}, application.ErrPostDraftNotFound
	}

	if err != nil {
		return application.PostDeleteReceipt{}, fmt.Errorf("lock post for deletion: %w", connectionError{cause: err})
	}

	observed, found, err := readPostDeletionToken(ctx, transaction.queries, command.PostID())
	if err != nil {
		return application.PostDeleteReceipt{}, err
	}

	if !found || observed != command.ExpectedState() {
		return application.PostDeleteReceipt{}, application.ErrPostDraftStale
	}

	deletedAt, err := transaction.queries.InsertPostDeleteReceipt(ctx, sqlgen.InsertPostDeleteReceiptParams{
		ActorID: authorSQLUUID(actor), CommandID: authorSQLUUID(command.CommandID()), PostID: postID,
		RequestHash: fingerprint[:], RequestID: audit.RequestID,
	})
	if err != nil {
		return application.PostDeleteReceipt{}, fmt.Errorf("keep post deletion receipt: %w", connectionError{cause: err})
	}

	return decodePostDeleteReceipt(command.PostID(), deletedAt)
}

func decodePostDeleteReceipt(
	postID identifier.ID, deletedAt pgtype.Timestamptz,
) (application.PostDeleteReceipt, error) {
	if !postID.IsV7() || !deletedAt.Valid || deletedAt.InfinityModifier != pgtype.Finite || deletedAt.Time.IsZero() {
		return application.PostDeleteReceipt{}, errPostDeleteStore
	}

	return application.PostDeleteReceipt{PostID: postID, DeletedAt: deletedAt.Time.UTC()}, nil
}
