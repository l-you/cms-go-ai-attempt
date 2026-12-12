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

var errPostPublishStore = errors.New("invalid post publish store or receipt")

// PostPublishStore binds publication writes to the restricted API pool.
type PostPublishStore struct{ pool *pgxpool.Pool }

// NewPostPublishStore binds the publication transaction adapter.
func NewPostPublishStore(pool *pgxpool.Pool) *PostPublishStore { return &PostPublishStore{pool: pool} }

// TransactPostPublish reports success after persistence commits.
func (store *PostPublishStore) TransactPostPublish(
	ctx context.Context, work func(application.PostPublishTransaction) error,
) error {
	if store == nil || store.pool == nil || ctx == nil || work == nil {
		return errPostPublishStore
	}

	return transactLocalCommand(ctx, store.pool, func(queries *sqlgen.Queries) error {
		return work(&postPublishTransaction{postDraftTransaction{queries: queries}})
	})
}

type postPublishTransaction struct{ postDraftTransaction }

func (transaction *postPublishTransaction) FindPostPublish(
	ctx context.Context, actor, commandID identifier.ID,
) (application.PostPublishReceipt, [32]byte, bool, error) {
	row, err := transaction.queries.ReadPostPublishReceipt(ctx, sqlgen.ReadPostPublishReceiptParams{
		ActorID: authorSQLUUID(actor), CommandID: authorSQLUUID(commandID),
	})

	var absent application.PostPublishReceipt

	if errors.Is(err, pgx.ErrNoRows) {
		return absent, [32]byte{}, false, nil
	}

	if err != nil {
		return absent, [32]byte{}, false, fmt.Errorf("read publish receipt: %w", connectionError{cause: err})
	}

	if len(row.RequestHash) != sha256.Size {
		return absent, [32]byte{}, false, errPostPublishStore
	}

	receipt, err := postPublishReceipt(
		row.PostID, row.SharedRevisionID, row.LocaleRevisionID, row.Locale, row.FirstPublishedAt,
	)

	return receipt, [32]byte(row.RequestHash), err == nil, err
}

func postPublishReceipt(
	post, shared, localized pgtype.UUID, code string, first pgtype.Timestamptz,
) (application.PostPublishReceipt, error) {
	var ids [3]identifier.ID

	for index, value := range [...]pgtype.UUID{post, shared, localized} {
		id, _ := identifier.FromBytes(value.Bytes)
		if !value.Valid || !id.IsV7() {
			return application.PostPublishReceipt{}, errPostPublishStore
		}

		ids[index] = id
	}

	parsed, err := locale.Parse(code)
	if err != nil || !first.Valid || first.InfinityModifier != pgtype.Finite || first.Time.IsZero() {
		return application.PostPublishReceipt{}, errPostPublishStore
	}

	return application.PostPublishReceipt{
		PostID: ids[0], SharedRevisionID: ids[1], LocaleRevisionID: ids[2], Locale: parsed,
		FirstPublishedAt: first.Time,
	}, nil
}
