package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/identity"
)

var errMediaDeleteStore = errors.New("invalid media deletion store or result")

// MediaDeleteStore binds deletion commands to the restricted API pool.
type MediaDeleteStore struct{ pool *pgxpool.Pool }

// NewMediaDeleteStore creates a storage port without modifying the database.
func NewMediaDeleteStore(pool *pgxpool.Pool) *MediaDeleteStore {
	return &MediaDeleteStore{pool: pool}
}

// TransactMediaDelete reports success only after PostgreSQL commit.
func (store *MediaDeleteStore) TransactMediaDelete(
	ctx context.Context, work func(application.MediaDeleteTransaction) error,
) error {
	if store == nil || store.pool == nil || ctx == nil || work == nil {
		return errMediaDeleteStore
	}

	return transactLocalCommand(ctx, store.pool, func(queries *sqlgen.Queries) error {
		return work(&mediaDeleteTransaction{queries: queries})
	})
}

type mediaDeleteTransaction struct{ queries *sqlgen.Queries }

func (transaction *mediaDeleteTransaction) LockActor(
	ctx context.Context, actor identifier.ID,
) (identity.User, bool, error) {
	return lockLocalCommandUser(ctx, transaction.queries, actor)
}

func (transaction *mediaDeleteTransaction) SubmitMediaDelete(
	ctx context.Context, actor, command, medium identifier.ID, audit application.AuditContext,
) (application.MediaDeleteReceipt, error) {
	_, err := transaction.queries.InsertMediaDeleteReceipt(ctx, sqlgen.InsertMediaDeleteReceiptParams{
		ActorID: authorSQLUUID(actor), CommandID: authorSQLUUID(command), MediaID: authorSQLUUID(medium),
		RequestID: audit.RequestID,
	})
	if err != nil {
		return application.MediaDeleteReceipt{}, mediaDeleteSQLError(err)
	}

	row, err := transaction.queries.ReadMediaDeleteReceipt(ctx, sqlgen.ReadMediaDeleteReceiptParams{
		ActorID: authorSQLUUID(actor), CommandID: authorSQLUUID(command),
	})
	if err != nil {
		return application.MediaDeleteReceipt{},
			fmt.Errorf("read media deletion receipt: %w", connectionError{cause: err})
	}

	resultID, err := optionalEditorID(row.MediaID)
	if err != nil || !resultID.IsV7() || !row.DeletedAt.Valid {
		return application.MediaDeleteReceipt{}, errMediaDeleteStore
	}

	return application.MediaDeleteReceipt{
		MediaID: resultID, DeletedAt: row.DeletedAt.Time, RequestID: row.RequestID,
	}, nil
}

func mediaDeleteSQLError(cause error) error {
	failure, matched := errors.AsType[*pgconn.PgError](cause)
	if !matched {
		return fmt.Errorf("submit media deletion: %w", connectionError{cause: cause})
	}

	switch failure.Code {
	case "23001":
		return application.ErrMediaDeleteReferenced
	case "23503", "23505", "23514":
		switch failure.ConstraintName {
		case "media_delete_active_actor":
			return application.ErrForbidden
		case "media_delete_live_transition", "media_delete_receipts_media_id_key", "media_delete_receipts_media_id_fkey":
			return application.ErrMediaDeleteNotFound
		}
	}

	return fmt.Errorf("submit media deletion: %w", connectionError{cause: cause})
}
