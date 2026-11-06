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
	authorTranslationEditedAudit   int16 = 5
	authorTranslationRestoredAudit int16 = 6
	authorTranslationAddedAudit    int16 = 7
)

func (transaction *authorTranslationTransaction) AcceptAuthorTranslation(
	ctx context.Context, actor identifier.ID, audit application.AuditContext,
	command content.AuthorTranslationCommand, fingerprint [32]byte,
) (application.AuthorTranslationReceipt, error) {
	parameters, auditID, err := authorTranslationParameters(actor, command)
	if err != nil {
		return application.AuthorTranslationReceipt{}, err
	}

	var action int16

	switch command.Action() {
	case content.AuthorTranslationEdit:
		action = authorTranslationEditedAudit
	case content.AuthorTranslationAdd:
		action = authorTranslationAddedAudit
	case content.AuthorTranslationRestore:
		parameters.SourceChangeID, err = transaction.restoreSourceChange(ctx, parameters, command.SourceRevisionID())
		if err != nil {
			return application.AuthorTranslationReceipt{}, err
		}

		action = authorTranslationRestoredAudit
	}

	err = transaction.queries.ClaimAuthorTranslation(ctx, sqlgen.ClaimAuthorTranslationParams{
		ActorID: parameters.ActorID, CommandID: parameters.CommandID, RequestHash: fingerprint[:],
	})
	if err != nil {
		return application.AuthorTranslationReceipt{}, fmt.Errorf("claim author translation: %w", connectionError{cause: err})
	}

	row, err := transaction.queries.SaveAuthorTranslationRevision(ctx, parameters)
	if err != nil {
		return application.AuthorTranslationReceipt{}, fmt.Errorf("save author translation: %w", connectionError{cause: err})
	}

	head, err := authorReadHead(row.RevisionID, row.RowVersion)
	if err != nil {
		return application.AuthorTranslationReceipt{}, err
	}

	err = transaction.completeAuthorTranslation(ctx, parameters, row, sqlgen.InsertAuthorTranslationAuditParams{
		AuditID: auditID, ActorID: parameters.ActorID, ActionCode: action, AuthorID: parameters.AuthorID,
		CommandID: parameters.CommandID, RequestID: audit.RequestID,
	})
	if err != nil {
		return application.AuthorTranslationReceipt{}, err
	}

	target := command.Target()

	return application.AuthorTranslationReceipt{AuthorID: target.AuthorID, Locale: target.Locale, Head: head}, nil
}

func (transaction *authorTranslationTransaction) completeUnchangedAuthorTranslation(
	ctx context.Context, parameters sqlgen.SaveAuthorTranslationRevisionParams, revision pgtype.UUID,
) error {
	input := sqlgen.CompleteUnchangedAuthorTranslationParams{
		ActorID: parameters.ActorID, CommandID: parameters.CommandID, AuthorID: parameters.AuthorID, RevisionID: revision,
	}

	updated, err := transaction.queries.CompleteUnchangedAuthorTranslation(ctx, input)
	if err != nil {
		return fmt.Errorf("complete unchanged author translation: %w", connectionError{cause: err})
	}

	if updated != 1 {
		return errAuthorTranslationStore
	}

	return nil
}

func (transaction *authorTranslationTransaction) restoreSourceChange(
	ctx context.Context, parameters sqlgen.SaveAuthorTranslationRevisionParams, sourceID identifier.ID,
) (pgtype.UUID, error) {
	source := sqlgen.FindAuthorTranslationRestoreSourceParams{
		AuthorID: parameters.AuthorID, Locale: parameters.Locale, RevisionID: authorSQLUUID(sourceID),
	}

	changeID, err := transaction.queries.FindAuthorTranslationRestoreSource(ctx, source)
	if errors.Is(err, pgx.ErrNoRows) {
		return pgtype.UUID{}, application.ErrAuthorTranslationSource
	}

	if err != nil {
		return pgtype.UUID{}, fmt.Errorf("read author restore source: %w", connectionError{cause: err})
	}

	return changeID, nil
}

func (transaction *authorTranslationTransaction) completeAuthorTranslation(
	ctx context.Context, parameters sqlgen.SaveAuthorTranslationRevisionParams,
	row sqlgen.SaveAuthorTranslationRevisionRow, audit sqlgen.InsertAuthorTranslationAuditParams,
) error {
	if row.Unchanged {
		return transaction.completeUnchangedAuthorTranslation(ctx, parameters, row.RevisionID)
	}

	_, err := transaction.queries.RefreshAuthorSearchDocument(ctx, sqlgen.RefreshAuthorSearchDocumentParams{
		AuthorID: parameters.AuthorID, Locale: pgtype.Text{String: parameters.Locale, Valid: true},
	})
	if err != nil {
		return fmt.Errorf("refresh author translation search: %w", connectionError{cause: err})
	}

	err = transaction.queries.InsertAuthorTranslationAudit(ctx, audit)
	if err != nil {
		return fmt.Errorf("insert author translation audit: %w", connectionError{cause: err})
	}

	updated, err := transaction.queries.CompleteAuthorTranslation(ctx, sqlgen.CompleteAuthorTranslationParams{
		AuthorID: parameters.AuthorID, RevisionID: parameters.RevisionID,
		ActorID: parameters.ActorID, CommandID: parameters.CommandID,
	})
	if err != nil {
		return fmt.Errorf("complete author translation: %w", connectionError{cause: err})
	}

	if updated != 1 {
		return errAuthorTranslationStore
	}

	return nil
}

func authorTranslationParameters(
	actor identifier.ID, command content.AuthorTranslationCommand,
) (sqlgen.SaveAuthorTranslationRevisionParams, pgtype.UUID, error) {
	target, localized := command.Target(), command.Translation()
	bio, hasBio := localized.Bio()

	var missing pgtype.UUID

	parameters := sqlgen.SaveAuthorTranslationRevisionParams{
		ActorID: authorSQLUUID(actor), CommandID: authorSQLUUID(command.CommandID()),
		AuthorID: authorSQLUUID(target.AuthorID), Locale: string(target.Locale),
		ExpectedVersion: target.ExpectedVersion, Name: localized.Name(), Bio: pgtype.Text{String: bio, Valid: hasBio},
		SourceChangeID: missing, RevisionID: missing, ChangeID: missing,
	}
	now := time.Now()
	auditID := missing

	for _, destination := range []*pgtype.UUID{&parameters.RevisionID, &parameters.ChangeID, &auditID} {
		id, err := identifier.NewV7(now)
		if err != nil {
			return sqlgen.SaveAuthorTranslationRevisionParams{}, missing, fmt.Errorf("generate translation identity: %w", err)
		}

		*destination = authorSQLUUID(id)
	}

	return parameters, auditID, nil
}
