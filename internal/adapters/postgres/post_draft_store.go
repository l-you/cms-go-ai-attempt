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
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/identity"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

var errPostDraftStore = errors.New("invalid post draft store or receipt")

// PostDraftStore binds localized writes to the restricted API pool.
type PostDraftStore struct{ pool *pgxpool.Pool }

// NewPostDraftStore binds the writer to the restricted API pool.
func NewPostDraftStore(pool *pgxpool.Pool) *PostDraftStore { return &PostDraftStore{pool: pool} }

// TransactPostDraft runs the command through PostgreSQL commit.
func (store *PostDraftStore) TransactPostDraft(
	ctx context.Context, work func(application.PostDraftTransaction) error,
) error {
	if store == nil || store.pool == nil || ctx == nil || work == nil {
		return errPostDraftStore
	}

	err := transactLocalCommand(ctx, store.pool, func(queries *sqlgen.Queries) error {
		return work(&postDraftTransaction{queries: queries})
	})

	return postSlugFailure(err)
}

func postSlugFailure(err error) error {
	failure, ok := errors.AsType[*pgconn.PgError](err)
	if ok && failure.Code == "23505" &&
		failure.ConstraintName == "post_slugs_pkey" {
		return application.ErrPostDraftSlugTaken
	}

	return err
}

type postDraftTransaction struct{ queries *sqlgen.Queries }

func (transaction *postDraftTransaction) LockActor(
	ctx context.Context, actor identifier.ID,
) (identity.User, bool, error) {
	return lockLocalCommandUser(ctx, transaction.queries, actor)
}

func (transaction *postDraftTransaction) FindPostDraft(
	ctx context.Context, actor, commandID identifier.ID,
) (application.PostDraftReceipt, [32]byte, bool, error) {
	row, err := transaction.queries.ReadPostDraftReceipt(ctx, sqlgen.ReadPostDraftReceiptParams{
		ActorID: authorSQLUUID(actor), CommandID: authorSQLUUID(commandID),
	})

	var absent application.PostDraftReceipt

	if errors.Is(err, pgx.ErrNoRows) {
		return absent, [32]byte{}, false, nil
	}

	if err != nil {
		return absent, [32]byte{}, false, fmt.Errorf("read draft receipt: %w", connectionError{cause: err})
	}

	if len(row.RequestHash) != sha256.Size {
		return absent, [32]byte{}, false, errPostDraftStore
	}

	receipt, err := postDraftReceipt(row.PostID, row.Locale, row.RevisionID, row.Sequence)

	return receipt, [32]byte(row.RequestHash), err == nil, err
}

func postDraftReceipt(
	post pgtype.UUID, code string, revision pgtype.UUID, sequence int64,
) (application.PostDraftReceipt, error) {
	postID, err := identifier.FromBytes(post.Bytes)
	if err != nil || !post.Valid || !postID.IsV7() {
		return application.PostDraftReceipt{}, errPostDraftStore
	}

	parsed, err := locale.Parse(code)
	if err != nil {
		return application.PostDraftReceipt{}, errPostDraftStore
	}

	head, err := authorReadHead(revision, sequence)

	return application.PostDraftReceipt{PostID: postID, Locale: parsed, Head: head}, err
}
