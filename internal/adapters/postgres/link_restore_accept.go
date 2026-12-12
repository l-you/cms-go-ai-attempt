package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/identifier"
)

func (transaction *externalLinkRestoreTransaction) AcceptExternalLinkRestore(
	ctx context.Context, actor identifier.ID, audit application.AuditContext,
	command content.ExternalLinkRestore, fingerprint [32]byte,
) (application.ExternalLinkRestoreReceipt, error) {
	var changeID, revisionID, auditID pgtype.UUID

	err := assignEditorialCreationIDs(&changeID, &revisionID, &auditID)
	if err != nil {
		return application.ExternalLinkRestoreReceipt{}, err
	}

	actorID, commandID := authorSQLUUID(actor), authorSQLUUID(command.CommandID())

	err = transaction.queries.ClaimExternalLinkRestore(ctx, sqlgen.ClaimExternalLinkRestoreParams{
		ActorID: actorID, CommandID: commandID, RequestHash: fingerprint[:],
	})
	if err != nil {
		return application.ExternalLinkRestoreReceipt{}, fmt.Errorf("claim link restore: %w", connectionError{cause: err})
	}

	target := command.Target()
	write := sqlgen.RestoreExternalLinkSharedParams{
		ActorID: actorID, CommandID: commandID, LinkID: authorSQLUUID(target.LinkID),
		ExpectedRevisionID: authorSQLUUID(target.ExpectedRevisionID), ExpectedVersion: target.ExpectedVersion,
		SourceRevisionID: authorSQLUUID(command.SourceRevisionID()), RevisionID: revisionID, ChangeID: changeID,
	}

	state, err := transaction.saveLinkRestore(ctx, write, string(target.Locale))
	if errors.Is(err, pgx.ErrNoRows) {
		return application.ExternalLinkRestoreReceipt{}, application.ErrExternalLinkRestoreSource
	}

	if err != nil {
		return application.ExternalLinkRestoreReceipt{}, externalLinkPersistenceError(err)
	}

	err = transaction.completeLinkRestore(ctx, write, auditID, audit.RequestID, target.Locale == "")
	if err != nil {
		return application.ExternalLinkRestoreReceipt{}, err
	}

	return application.ExternalLinkRestoreReceipt{LinkID: target.LinkID, Locale: target.Locale, State: state}, nil
}

func (transaction *externalLinkRestoreTransaction) saveLinkRestore(
	ctx context.Context, write sqlgen.RestoreExternalLinkSharedParams, code string,
) (application.ExternalLinkRestoreState, error) {
	var state application.ExternalLinkRestoreState

	if code == "" {
		row, err := transaction.queries.RestoreExternalLinkShared(ctx, write)
		if err != nil {
			return state, fmt.Errorf("restore shared link: %w", err)
		}

		state.Head, err = authorReadHead(row.ID, row.RowVersion)
		state.Retired = row.DeletedAt.Valid

		return state, err
	}

	row, err := transaction.queries.RestoreExternalLinkTranslation(ctx, sqlgen.RestoreExternalLinkTranslationParams{
		LinkID: write.LinkID, Locale: code, ExpectedRevisionID: write.ExpectedRevisionID,
		ExpectedVersion: write.ExpectedVersion, SourceRevisionID: write.SourceRevisionID,
		RevisionID: write.RevisionID, ChangeID: write.ChangeID, ActorID: write.ActorID, CommandID: write.CommandID,
	})
	if err != nil {
		return state, fmt.Errorf("restore link title: %w", err)
	}

	state.Head, err = authorReadHead(row.ID, row.RowVersion)

	return state, err
}

func (transaction *externalLinkRestoreTransaction) completeLinkRestore(
	ctx context.Context, write sqlgen.RestoreExternalLinkSharedParams, auditID pgtype.UUID, requestID string, shared bool,
) error {
	err := transaction.queries.InsertExternalLinkRestoreAudit(ctx, sqlgen.InsertExternalLinkRestoreAuditParams{
		AuditID: auditID, ActorID: write.ActorID, LinkID: write.LinkID, CommandID: write.CommandID, RequestID: requestID,
	})
	if err != nil {
		return fmt.Errorf("audit link restore: %w", connectionError{cause: err})
	}

	var absent pgtype.UUID

	receipt := sqlgen.CompleteExternalLinkRestoreParams{
		LinkID: write.LinkID, ActorID: write.ActorID, CommandID: write.CommandID,
		GlobalRevisionID: absent, LocaleRevisionID: absent,
	}
	if shared {
		receipt.GlobalRevisionID = write.RevisionID
	} else {
		receipt.LocaleRevisionID = write.RevisionID
	}

	updated, err := transaction.queries.CompleteExternalLinkRestore(ctx, receipt)
	if err != nil {
		return fmt.Errorf("complete link restore: %w", connectionError{cause: err})
	}

	if updated != 1 {
		return errExternalLinkRestoreStore
	}

	return nil
}
