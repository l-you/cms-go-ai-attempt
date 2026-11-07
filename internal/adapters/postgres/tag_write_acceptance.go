package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/identifier"
)

const (
	tagIdentifierEditedAudit int16 = 12
	tagSharedRestoredAudit   int16 = 13
	tagRetiredAudit          int16 = 14
	tagLocaleAddedAudit      int16 = 15
	tagTitleEditedAudit      int16 = 16
	tagTitleRestoredAudit    int16 = 17
)

type savedTagWrite struct {
	revision  pgtype.UUID
	version   int64
	retired   bool
	unchanged bool
}

func (transaction *tagWriteTransaction) AcceptTagWrite(
	ctx context.Context, actor identifier.ID, audit application.AuditContext,
	command content.TagWriteCommand, fingerprint [32]byte,
) (application.TagWriteReceipt, error) {
	parameters, auditID, err := tagWriteParameters(actor, command)
	if err != nil {
		return application.TagWriteReceipt{}, err
	}

	err = transaction.queries.ClaimTagWrite(ctx, sqlgen.ClaimTagWriteParams{
		ActorID: parameters.ActorID, CommandID: parameters.CommandID, RequestHash: fingerprint[:],
	})
	if err != nil {
		return application.TagWriteReceipt{}, fmt.Errorf("claim tag write: %w", connectionError{cause: err})
	}

	saved, err := transaction.saveTagWrite(ctx, parameters, command)
	if errors.Is(err, pgx.ErrNoRows) && command.Action() == content.TagRestore {
		return application.TagWriteReceipt{}, application.ErrTagRestoreSource
	}

	if err != nil {
		return application.TagWriteReceipt{}, err
	}

	err = transaction.completeTagWrite(ctx, command, saved, sqlgen.InsertTagWriteAuditParams{
		AuditID: auditID, ActorID: parameters.ActorID, ActionCode: tagWriteAuditAction(command),
		TagID: parameters.TagID, CommandID: parameters.CommandID, RequestID: audit.RequestID,
	})
	if err != nil {
		return application.TagWriteReceipt{}, err
	}

	head, err := authorReadHead(saved.revision, saved.version)

	return application.TagWriteReceipt{
		TagID: command.Target().TagID, Locale: command.Target().Locale,
		State: application.TagWriteState{Head: head, Retired: saved.retired},
	}, err
}

func (transaction *tagWriteTransaction) saveTagWrite(
	ctx context.Context, parameters sqlgen.SaveTagSharedRevisionParams, command content.TagWriteCommand,
) (savedTagWrite, error) {
	if command.Target().Shared() {
		row, err := transaction.queries.SaveTagSharedRevision(ctx, parameters)
		if err != nil {
			return savedTagWrite{}, tagPersistenceError(err)
		}

		return savedTagWrite{
			revision: row.RevisionID, version: row.RowVersion, retired: row.Retired, unchanged: row.Unchanged,
		}, nil
	}

	row, err := transaction.queries.SaveTagTranslationRevision(ctx, sqlgen.SaveTagTranslationRevisionParams{
		TagID: parameters.TagID, Title: command.Translation().Title(), Locale: string(command.Target().Locale),
		SourceRevisionID: parameters.SourceRevisionID, ExpectedRevisionID: parameters.ExpectedRevisionID,
		ExpectedVersion: parameters.ExpectedVersion, RevisionID: parameters.RevisionID,
		ChangeID: parameters.ChangeID, ActorID: parameters.ActorID, CommandID: parameters.CommandID,
	})
	if err != nil {
		return savedTagWrite{}, tagPersistenceError(err)
	}

	return savedTagWrite{
		revision: row.RevisionID, version: row.RowVersion, retired: false, unchanged: row.Unchanged,
	}, nil
}

func (transaction *tagWriteTransaction) completeTagWrite(
	ctx context.Context, command content.TagWriteCommand, saved savedTagWrite, audit sqlgen.InsertTagWriteAuditParams,
) error {
	var shared, localized pgtype.UUID

	if command.Target().Shared() {
		shared = saved.revision
	} else {
		localized = saved.revision
	}

	if !saved.unchanged {
		_, err := transaction.queries.RefreshTagSearchDocuments(ctx, sqlgen.RefreshTagSearchDocumentsParams{
			TagID: audit.TagID, Locale: pgtype.Text{String: string(command.Target().Locale), Valid: !command.Target().Shared()},
		})
		if err != nil {
			return fmt.Errorf("refresh tag write search: %w", connectionError{cause: err})
		}

		err = transaction.queries.InsertTagWriteAudit(ctx, audit)
		if err != nil {
			return fmt.Errorf("insert tag write audit: %w", connectionError{cause: err})
		}
	}

	count, err := transaction.queries.CompleteTagWrite(ctx, sqlgen.CompleteTagWriteParams{
		ActorID: audit.ActorID, CommandID: audit.CommandID, TagID: audit.TagID,
		GlobalRevisionID: shared, LocaleRevisionID: localized, Unchanged: saved.unchanged,
	})
	if err != nil {
		return fmt.Errorf("complete tag write: %w", connectionError{cause: err})
	}

	if count != 1 {
		return errTagWriteStore
	}

	return nil
}

func tagWriteParameters(
	actor identifier.ID, command content.TagWriteCommand,
) (sqlgen.SaveTagSharedRevisionParams, pgtype.UUID, error) {
	target := command.Target()

	var missing pgtype.UUID

	action := int16(application.MetadataUpdate)
	if command.Action() == content.TagRestore {
		action = int16(application.MetadataRestore)
	} else if command.Action() == content.TagRetire {
		action = int16(application.MetadataDelete)
	}

	parameters := sqlgen.SaveTagSharedRevisionParams{
		TagID: authorSQLUUID(target.TagID), ExpectedRevisionID: authorSQLUUID(target.ExpectedRevisionID),
		ExpectedVersion: target.ExpectedVersion, Identifier: command.Identifier().String(), ActionCode: action,
		SourceRevisionID: authorSQLUUID(command.SourceRevisionID()), RevisionID: missing, ChangeID: missing,
		ActorID: authorSQLUUID(actor), CommandID: authorSQLUUID(command.CommandID()),
	}
	auditID, now := missing, time.Now()

	for _, destination := range []*pgtype.UUID{&parameters.RevisionID, &parameters.ChangeID, &auditID} {
		id, err := identifier.NewV7(now)
		if err != nil {
			return sqlgen.SaveTagSharedRevisionParams{}, missing, fmt.Errorf("generate tag write identity: %w", err)
		}

		*destination = authorSQLUUID(id)
	}

	return parameters, auditID, nil
}

func tagWriteAuditAction(command content.TagWriteCommand) int16 {
	switch command.Action() {
	case content.TagEdit:
		if command.Target().Shared() {
			return tagIdentifierEditedAudit
		}

		return tagTitleEditedAudit
	case content.TagRestore:
		if command.Target().Shared() {
			return tagSharedRestoredAudit
		}

		return tagTitleRestoredAudit
	case content.TagRetire:
		return tagRetiredAudit
	case content.TagAddLocale:
		return tagLocaleAddedAudit
	default:
		return 0
	}
}
