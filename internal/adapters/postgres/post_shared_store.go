package postgres

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/identifier"
)

// PostSharedDraftStore owns transactions on the restricted API pool.
type PostSharedDraftStore struct{ pool *pgxpool.Pool }

// NewPostSharedDraftStore binds the shared writer to the API pool.
func NewPostSharedDraftStore(pool *pgxpool.Pool) *PostSharedDraftStore {
	return &PostSharedDraftStore{pool: pool}
}

// TransactPostSharedDraft completes PostgreSQL commit before reporting success.
func (store *PostSharedDraftStore) TransactPostSharedDraft(
	ctx context.Context, work func(application.PostSharedDraftTransaction) error,
) error {
	if store == nil || store.pool == nil || ctx == nil || work == nil {
		return errPostDraftStore
	}

	return transactLocalCommand(ctx, store.pool, func(queries *sqlgen.Queries) error {
		return work(&postSharedDraftTransaction{postDraftTransaction{queries: queries}})
	})
}

type postSharedDraftTransaction struct{ postDraftTransaction }

func (transaction *postSharedDraftTransaction) FindPostSharedDraft(
	ctx context.Context, actor, commandID identifier.ID,
) (application.PostSharedDraftReceipt, [32]byte, bool, error) {
	var absent application.PostSharedDraftReceipt

	row, err := transaction.queries.ReadPostSharedReceipt(ctx, sqlgen.ReadPostSharedReceiptParams{
		ActorID: authorSQLUUID(actor), CommandID: authorSQLUUID(commandID),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return absent, [32]byte{}, false, nil
	}

	if err != nil {
		return absent, [32]byte{}, false, fmt.Errorf("read shared receipt: %w", connectionError{cause: err})
	}

	if len(row.RequestHash) != sha256.Size {
		return absent, [32]byte{}, false, errPostDraftStore
	}

	receipt, err := sharedDraftReceipt(row.PostID, row.RevisionID, row.Sequence)

	return receipt, [32]byte(row.RequestHash), err == nil, err
}

func sharedDraftReceipt(
	post, revision pgtype.UUID, sequence int64,
) (application.PostSharedDraftReceipt, error) {
	postID, err := identifier.FromBytes(post.Bytes)
	if err != nil || !post.Valid || !postID.IsV7() {
		return application.PostSharedDraftReceipt{}, errPostDraftStore
	}

	head, err := authorReadHead(revision, sequence)

	return application.PostSharedDraftReceipt{PostID: postID, Head: head}, err
}

func (transaction *postSharedDraftTransaction) AcceptPostSharedDraft(
	ctx context.Context, actor identifier.ID, audit application.AuditContext,
	command content.PostSharedDraft, fingerprint [32]byte,
) (application.PostSharedDraftReceipt, error) {
	params, err := sharedDraftWriteParams(actor, command)
	if err != nil {
		return application.PostSharedDraftReceipt{}, err
	}

	saved, err := transaction.queries.AppendPostSharedDraft(ctx, params)
	if errors.Is(err, pgx.ErrNoRows) {
		return application.PostSharedDraftReceipt{}, transaction.missingSharedDraft(ctx, params.PostID)
	}

	if err != nil {
		return application.PostSharedDraftReceipt{}, fmt.Errorf("append shared draft: %w", connectionError{cause: err})
	}

	err = transaction.queries.InsertPostSharedReceipt(ctx, sqlgen.InsertPostSharedReceiptParams{
		ActorID: params.ActorID, CommandID: params.CommandID, RequestHash: fingerprint[:],
		PostID: params.PostID, ChangeID: params.ChangeID, RevisionID: saved.ID,
		Sequence: saved.Sequence, RequestID: audit.RequestID,
	})
	if err != nil {
		return application.PostSharedDraftReceipt{}, fmt.Errorf("insert shared receipt: %w", connectionError{cause: err})
	}

	return sharedDraftReceipt(params.PostID, saved.ID, saved.Sequence)
}

func (transaction *postSharedDraftTransaction) missingSharedDraft(ctx context.Context, post pgtype.UUID) error {
	_, err := transaction.queries.ReadLivePostSharedHead(ctx, post)
	if errors.Is(err, pgx.ErrNoRows) {
		return application.ErrPostDraftNotFound
	}

	if err != nil {
		return fmt.Errorf("read shared draft: %w", connectionError{cause: err})
	}

	return application.ErrPostDraftStale
}

func sharedDraftWriteParams(
	actor identifier.ID, command content.PostSharedDraft,
) (sqlgen.AppendPostSharedDraftParams, error) {
	var params sqlgen.AppendPostSharedDraftParams

	now := time.Now()

	revision, err := identifier.NewV7(now)
	if err != nil {
		return params, fmt.Errorf("generate shared revision ID: %w", err)
	}

	change, err := identifier.NewV7(now)
	if err != nil {
		return params, fmt.Errorf("generate shared change ID: %w", err)
	}

	input := command.Input()
	params.PostID, params.ExpectedRevisionID = authorSQLUUID(input.PostID), authorSQLUUID(input.ExpectedRevisionID)
	params.ActorID, params.CommandID = authorSQLUUID(actor), authorSQLUUID(command.CommandID())
	params.RevisionID, params.ChangeID = authorSQLUUID(revision), authorSQLUUID(change)
	params.AttachmentID = authorSQLUUID(input.AttachmentID)
	params.AuthorIds, params.TagIds = postRelationUUIDs(input.AuthorIDs), postRelationUUIDs(input.TagIDs)

	return params, nil
}
