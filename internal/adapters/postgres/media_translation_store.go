package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/identity"
	"github.com/RevoTale/cms-go/internal/core/media"
)

var errMediaTranslationStore = errors.New("invalid media translation store or receipt")

// MediaTranslationStore submits commands with the restricted API role.
type MediaTranslationStore struct{ pool *pgxpool.Pool }

// NewMediaTranslationStore binds the media commands to the API pool.
func NewMediaTranslationStore(pool *pgxpool.Pool) *MediaTranslationStore {
	return &MediaTranslationStore{pool: pool}
}

// TransactMediaTranslation holds authority through commit or rollback.
func (store *MediaTranslationStore) TransactMediaTranslation(
	ctx context.Context, work func(application.MediaTranslationTransaction) error,
) error {
	if store == nil || store.pool == nil || ctx == nil || work == nil {
		return errMediaTranslationStore
	}

	return transactLocalCommand(ctx, store.pool, func(queries *sqlgen.Queries) error {
		return work(&mediaTranslationTransaction{queries: queries})
	})
}

type mediaTranslationTransaction struct{ queries *sqlgen.Queries }

func (transaction *mediaTranslationTransaction) LockActor(
	ctx context.Context, actor identifier.ID,
) (identity.User, bool, error) {
	return lockLocalCommandUser(ctx, transaction.queries, actor)
}

func (transaction *mediaTranslationTransaction) SubmitMediaTranslation(
	ctx context.Context, actor identifier.ID, audit application.AuditContext, command media.TranslationCommand,
) (application.MediaTranslationReceipt, bool, error) {
	params := mediaTranslationParams(actor, audit, command)

	_, err := transaction.queries.InsertMediaTranslationCommand(ctx, params)
	if err != nil {
		return application.MediaTranslationReceipt{}, false, mediaTranslationSQLError(err)
	}

	row, err := transaction.queries.ReadMediaTranslationCommand(ctx, sqlgen.ReadMediaTranslationCommandParams{
		ActorID: params.ActorID, CommandID: params.CommandID, MediaID: params.MediaID,
		Locale: params.Locale, ExpectedVersion: params.ExpectedVersion, Action: params.Action, AltText: params.AltText,
		Description: params.Description, Caption: params.Caption, SourceRevisionID: params.SourceRevisionID,
		ExpectedRevisionID: params.ExpectedRevisionID,
	})
	if err != nil {
		return application.MediaTranslationReceipt{}, false,
			fmt.Errorf("read media translation receipt: %w", connectionError{cause: err})
	}

	if !row.Matches {
		var absent application.MediaTranslationReceipt

		return absent, false, nil
	}

	if !row.ResultVersion.Valid || !row.Unchanged.Valid {
		return application.MediaTranslationReceipt{}, false, errMediaTranslationStore
	}

	head, err := authorReadHead(row.ResultRevisionID, row.ResultVersion.Int64)
	if err != nil {
		return application.MediaTranslationReceipt{}, false, errMediaTranslationStore
	}

	return application.MediaTranslationReceipt{
		Scope: application.MediaTextScope{MediaID: command.MediaID(), Locale: command.Locale()},
		Head:  head, Unchanged: row.Unchanged.Bool, RequestID: row.RequestID,
	}, true, nil
}

func mediaTranslationParams(
	actor identifier.ID, audit application.AuditContext, command media.TranslationCommand,
) sqlgen.InsertMediaTranslationCommandParams {
	text := command.Text()
	description, hasDescription := text.Description()
	caption, hasCaption := text.Caption()

	return sqlgen.InsertMediaTranslationCommandParams{
		ActorID: authorSQLUUID(actor), CommandID: authorSQLUUID(command.ID()), MediaID: authorSQLUUID(command.MediaID()),
		Locale: string(command.Locale()), ExpectedVersion: command.ExpectedVersion(), Action: int16(command.Action()),
		AltText:          pgtype.Text{String: text.Alt(), Valid: command.Action() != media.TranslationRestore},
		Description:      pgtype.Text{String: description, Valid: hasDescription},
		Caption:          pgtype.Text{String: caption, Valid: hasCaption},
		SourceRevisionID: authorSQLUUID(command.SourceRevisionID()), RequestID: audit.RequestID,
		ExpectedRevisionID: authorSQLUUID(command.ExpectedRevisionID()),
	}
}

func mediaTranslationSQLError(cause error) error {
	failure, matched := errors.AsType[*pgconn.PgError](cause)
	if matched && (failure.Code == "23503" || failure.Code == "23514") {
		switch failure.ConstraintName {
		case "media_translation_command_receipts_media_id_fkey", "media_translation_command_live_media":
			return application.ErrMediaTranslationNotFound
		case "media_translation_command_receipts_locale_fkey", "media_translation_command_enabled_locale":
			return application.ErrMediaTranslationLocale
		case "media_translation_command_actor":
			return application.ErrForbidden
		case "media_translation_command_version", "media_translation_command_expected_head":
			return application.ErrMediaTranslationStale
		case "media_translation_command_source":
			return application.ErrMediaTranslationSource
		}
	}

	return fmt.Errorf("submit media translation: %w", connectionError{cause: cause})
}
