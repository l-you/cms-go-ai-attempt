package postgres

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/identity"
)

var errTagCreationStore = errors.New("invalid tag creation storage or receipt")

// TagCreationStore owns bounded tag creation transactions on the restricted API pool.
type TagCreationStore struct{ pool *pgxpool.Pool }

// NewTagCreationStore binds tag creation to the API pool.
func NewTagCreationStore(pool *pgxpool.Pool) *TagCreationStore { return &TagCreationStore{pool: pool} }

// TransactTagCreation returns success only after the PostgreSQL transaction commits.
func (store *TagCreationStore) TransactTagCreation(
	ctx context.Context, work func(application.TagCreationTransaction) error,
) error {
	if store == nil || store.pool == nil || ctx == nil || work == nil {
		return errTagCreationStore
	}

	return transactLocalCommand(ctx, store.pool, func(queries *sqlgen.Queries) error {
		return work(&tagCreationTransaction{queries: queries})
	})
}

type tagCreationTransaction struct{ queries *sqlgen.Queries }

func (transaction *tagCreationTransaction) LockActor(
	ctx context.Context, actor identifier.ID,
) (identity.User, bool, error) {
	return lockLocalCommandUser(ctx, transaction.queries, actor)
}

func (transaction *tagCreationTransaction) FindTagCreation(
	ctx context.Context, actor, commandID identifier.ID,
) (application.TagCreationReceipt, [32]byte, bool, error) {
	row, err := transaction.queries.ReadTagCreationReceipt(ctx, sqlgen.ReadTagCreationReceiptParams{
		ActorID: authorSQLUUID(actor), CommandID: authorSQLUUID(commandID),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		var absent application.TagCreationReceipt

		return absent, [32]byte{}, false, nil
	}

	if err != nil {
		return application.TagCreationReceipt{}, [32]byte{}, false,
			fmt.Errorf("read tag creation receipt: %w", connectionError{cause: err})
	}

	if len(row.RequestHash) != sha256.Size {
		return application.TagCreationReceipt{}, [32]byte{}, false, errTagCreationStore
	}

	receipt, err := tagCreationReceipt(row.ResultTagID, row.ResultTagGlobalRevisionID, row.ResultTagLocaleRevisionID)

	return receipt, [32]byte(row.RequestHash), err == nil, err
}

func tagCreationReceipt(tag, global, localized pgtype.UUID) (application.TagCreationReceipt, error) {
	ids, err := decodeEditorialCreationIDs(tag, global, localized)

	return application.TagCreationReceipt{TagID: ids[0], GlobalRevisionID: ids[1], LocaleRevisionID: ids[2]}, err
}

func (transaction *tagCreationTransaction) AcceptTagCreation(
	ctx context.Context, actor identifier.ID, audit application.AuditContext,
	request content.TagCreation, fingerprint [32]byte,
) (application.TagCreationReceipt, error) {
	parameters, auditID, err := tagCreationParameters(actor, request)
	if err != nil {
		return application.TagCreationReceipt{}, err
	}

	err = transaction.queries.ClaimTagCreation(ctx, sqlgen.ClaimTagCreationParams{
		ActorID: parameters.ActorID, CommandID: parameters.CommandID, RequestHash: fingerprint[:],
	})
	if err != nil {
		return application.TagCreationReceipt{}, fmt.Errorf("claim tag creation: %w", connectionError{cause: err})
	}

	created, err := transaction.queries.CreateTagWithInitialTranslation(ctx, parameters)
	if err != nil {
		return application.TagCreationReceipt{}, tagCreationInsertError(err)
	}

	err = transaction.completeTagCreation(ctx, parameters, created, auditID, audit.RequestID)
	if err != nil {
		return application.TagCreationReceipt{}, err
	}

	return tagCreationReceipt(created.TagID, created.GlobalRevisionID, created.LocaleRevisionID)
}

func (transaction *tagCreationTransaction) completeTagCreation(
	ctx context.Context, parameters sqlgen.CreateTagWithInitialTranslationParams,
	created sqlgen.CreateTagWithInitialTranslationRow, auditID pgtype.UUID, requestID string,
) error {
	_, err := transaction.queries.RefreshTagSearchDocuments(ctx, sqlgen.RefreshTagSearchDocumentsParams{
		TagID: created.TagID, Locale: pgtype.Text{String: parameters.Locale, Valid: true},
	})
	if err != nil {
		return fmt.Errorf("refresh initial tag search: %w", connectionError{cause: err})
	}

	err = transaction.queries.InsertTagCreationAudit(ctx, sqlgen.InsertTagCreationAuditParams{
		AuditID: auditID, ActorID: parameters.ActorID, TagID: created.TagID,
		CommandID: parameters.CommandID, RequestID: requestID,
	})
	if err != nil {
		return fmt.Errorf("insert tag creation audit: %w", connectionError{cause: err})
	}

	updated, err := transaction.queries.CompleteTagCreation(ctx, sqlgen.CompleteTagCreationParams{
		ActorID: parameters.ActorID, CommandID: parameters.CommandID, TagID: created.TagID,
		GlobalRevisionID: created.GlobalRevisionID, LocaleRevisionID: created.LocaleRevisionID,
	})
	if err != nil {
		return fmt.Errorf("complete tag creation: %w", connectionError{cause: err})
	}

	if updated != 1 {
		return errTagCreationStore
	}

	return nil
}

func tagCreationParameters(
	actor identifier.ID, request content.TagCreation,
) (sqlgen.CreateTagWithInitialTranslationParams, pgtype.UUID, error) {
	translation := request.Translation()

	var absent pgtype.UUID

	parameters := sqlgen.CreateTagWithInitialTranslationParams{
		ActorID: authorSQLUUID(actor), CommandID: authorSQLUUID(request.CommandID()),
		TagID: absent, ChangeID: absent, GlobalRevisionID: absent, LocaleRevisionID: absent,
		Identifier: request.Identifier().String(), Locale: string(translation.Locale()), Title: translation.Title(),
	}
	auditID, now := absent, time.Now()

	for _, target := range []*pgtype.UUID{
		&parameters.TagID, &parameters.ChangeID, &parameters.GlobalRevisionID, &parameters.LocaleRevisionID, &auditID,
	} {
		id, err := identifier.NewV7(now)
		if err != nil {
			return sqlgen.CreateTagWithInitialTranslationParams{}, absent, fmt.Errorf("generate tag identity: %w", err)
		}

		*target = authorSQLUUID(id)
	}

	return parameters, auditID, nil
}

func tagCreationInsertError(cause error) error {
	databaseError, found := errors.AsType[*pgconn.PgError](cause)
	if found && databaseError.ConstraintName == "tags_identifier_key" {
		return errors.Join(application.ErrTagIdentifierTaken, connectionError{cause: cause})
	}

	return fmt.Errorf("insert tag creation: %w", connectionError{cause: cause})
}
