package postgres

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

var errPostWideUnpublishStore = errors.New("invalid whole-post withdrawal store or receipt")

// PostWideUnpublishStore binds whole-post withdrawal to the restricted API pool.
type PostWideUnpublishStore struct{ pool *pgxpool.Pool }

// NewPostWideUnpublishStore binds the withdrawal adapter to the existing transaction pool.
func NewPostWideUnpublishStore(pool *pgxpool.Pool) *PostWideUnpublishStore {
	return &PostWideUnpublishStore{pool: pool}
}

// TransactPostWideUnpublish reports success after the database accepts the full batch.
func (store *PostWideUnpublishStore) TransactPostWideUnpublish(
	ctx context.Context, work func(application.PostWideUnpublishTransaction) error,
) error {
	if store == nil || store.pool == nil || ctx == nil || work == nil {
		return errPostWideUnpublishStore
	}

	return transactLocalCommand(ctx, store.pool, func(queries *sqlgen.Queries) error {
		return work(&postWideUnpublishTransaction{postDraftTransaction{queries: queries}})
	})
}

type postWideUnpublishTransaction struct{ postDraftTransaction }

func (transaction *postWideUnpublishTransaction) FindPostWideUnpublish(
	ctx context.Context, actor, commandID identifier.ID,
) (application.PostWideUnpublishReceipt, [32]byte, bool, error) {
	var absent application.PostWideUnpublishReceipt

	rows, err := transaction.queries.ReadPostWideUnpublishReceipt(ctx, sqlgen.ReadPostWideUnpublishReceiptParams{
		ActorID: authorSQLUUID(actor), CommandID: authorSQLUUID(commandID),
	})
	if err != nil {
		return absent, [32]byte{}, false,
			fmt.Errorf("read whole-post receipt: %w", connectionError{cause: err})
	}

	if len(rows) == 0 {
		return absent, [32]byte{}, false, nil
	}

	receipt, err := readPostWideUnpublishReceipt(rows)
	if err != nil {
		return absent, [32]byte{}, false, err
	}

	return receipt, [32]byte(rows[0].RequestHash), true, nil
}

func readPostWideUnpublishReceipt(
	rows []sqlgen.ReadPostWideUnpublishReceiptRow,
) (application.PostWideUnpublishReceipt, error) {
	header := rows[0]
	if len(header.RequestHash) != sha256.Size || len(rows) != int(header.LocaleCount) {
		return application.PostWideUnpublishReceipt{}, errPostWideUnpublishStore
	}

	published, err := postPublishReceipt(
		header.PostID, header.SharedRevisionID, header.LocaleRevisionID, header.Locale, header.FirstPublishedAt,
	)
	if err != nil {
		return application.PostWideUnpublishReceipt{}, err
	}

	heads := make([]content.PublishedLocaleHead, 0, len(rows))

	for _, row := range rows {
		head, err := parsePublishedLocaleHead(row.Locale, row.LocaleRevisionID)
		if err != nil {
			return application.PostWideUnpublishReceipt{}, err
		}

		heads = append(heads, head)
	}

	return application.PostWideUnpublishReceipt{
		PostID: published.PostID, SharedRevisionID: published.SharedRevisionID,
		FirstPublishedAt: published.FirstPublishedAt, Locales: heads,
	}, nil
}

func parsePublishedLocaleHead(code string, revision pgtype.UUID) (content.PublishedLocaleHead, error) {
	parsed, err := locale.Parse(code)
	revisionID, _ := identifier.FromBytes(revision.Bytes)

	if err != nil || !revision.Valid || !revisionID.IsV7() {
		return content.PublishedLocaleHead{}, errPostWideUnpublishStore
	}

	return content.PublishedLocaleHead{Locale: parsed, RevisionID: revisionID}, nil
}
