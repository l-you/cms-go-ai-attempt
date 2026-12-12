package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/identifier"
)

func (transaction *externalLinkWriteTransaction) AcceptExternalLinkWrite(
	ctx context.Context, actor identifier.ID, audit application.AuditContext,
	command content.ExternalLinkWrite, fingerprint [32]byte,
) (application.ExternalLinkWriteReceipt, error) {
	var revision, change, auditID pgtype.UUID

	err := assignEditorialCreationIDs(&revision, &change, &auditID)
	if err != nil {
		return application.ExternalLinkWriteReceipt{}, err
	}

	target := command.Target()
	write := sqlgen.RetireExternalLinkParams{
		ActorID: authorSQLUUID(actor), CommandID: authorSQLUUID(command.CommandID()), LinkID: authorSQLUUID(target.LinkID),
		ExpectedRevisionID: authorSQLUUID(target.ExpectedRevisionID), ExpectedVersion: target.ExpectedVersion,
		RevisionID: revision, ChangeID: change,
	}

	err = transaction.queries.ClaimExternalLinkWrite(ctx, sqlgen.ClaimExternalLinkWriteParams{
		ActorID: write.ActorID, CommandID: write.CommandID, RequestHash: fingerprint[:],
	})
	if err != nil {
		return application.ExternalLinkWriteReceipt{}, fmt.Errorf("claim link write: %w", connectionError{cause: err})
	}

	head, action, err := transaction.saveLinkWrite(ctx, write, command)
	if err != nil {
		return application.ExternalLinkWriteReceipt{}, err
	}

	err = transaction.completeLinkWrite(ctx, write, auditID, audit.RequestID, action, target.Locale == "")
	if err != nil {
		return application.ExternalLinkWriteReceipt{}, err
	}

	return application.ExternalLinkWriteReceipt{
		LinkID: target.LinkID, Locale: target.Locale, Head: head, Retired: command.Action() == content.ExternalLinkRetire,
	}, nil
}

const (
	linkTargetEditedAudit int16 = 20
	linkTitleEditedAudit  int16 = 21
	linkLocaleAddedAudit  int16 = 22
	linkRetiredAudit      int16 = 23
)

func (transaction *externalLinkWriteTransaction) saveLinkWrite(
	ctx context.Context, write sqlgen.RetireExternalLinkParams, command content.ExternalLinkWrite,
) (application.MetadataHead, int16, error) {
	switch command.Action() {
	case content.ExternalLinkEditTarget:
		row, err := transaction.queries.EditExternalLinkTarget(ctx, sqlgen.EditExternalLinkTargetParams{
			LinkID: write.LinkID, TargetUrl: command.URL().String(), ExpectedRevisionID: write.ExpectedRevisionID,
			ExpectedVersion: write.ExpectedVersion, RevisionID: write.RevisionID, ChangeID: write.ChangeID,
			ActorID: write.ActorID, CommandID: write.CommandID,
		})

		return savedExternalLinkWrite(row.ID, row.RowVersion, linkTargetEditedAudit, err)
	case content.ExternalLinkEditTitle, content.ExternalLinkAddLocale:
		row, err := transaction.queries.SaveExternalLinkTitle(ctx, sqlgen.SaveExternalLinkTitleParams{
			LinkID: write.LinkID, Locale: string(command.Target().Locale), Title: command.Translation().Title(),
			ExpectedRevisionID: write.ExpectedRevisionID, ExpectedVersion: write.ExpectedVersion,
			RevisionID: write.RevisionID, ChangeID: write.ChangeID, ActorID: write.ActorID, CommandID: write.CommandID,
		})

		action := linkTitleEditedAudit
		if command.Action() == content.ExternalLinkAddLocale {
			action = linkLocaleAddedAudit
		}

		return savedExternalLinkWrite(row.ID, row.RowVersion, action, err)
	case content.ExternalLinkRetire:
		row, err := transaction.queries.RetireExternalLink(ctx, write)

		return savedExternalLinkWrite(row.ID, row.RowVersion, linkRetiredAudit, err)
	default:
		return application.MetadataHead{}, 0, application.ErrInvalidExternalLinkWrite
	}
}

func savedExternalLinkWrite(
	revision pgtype.UUID, version int64, action int16, cause error,
) (application.MetadataHead, int16, error) {
	if cause != nil {
		return application.MetadataHead{}, 0, externalLinkPersistenceError(cause)
	}

	head, err := authorReadHead(revision, version)

	return head, action, err
}

func (transaction *externalLinkWriteTransaction) completeLinkWrite(
	ctx context.Context, write sqlgen.RetireExternalLinkParams, auditID pgtype.UUID, requestID string,
	action int16, shared bool,
) error {
	err := transaction.queries.InsertExternalLinkWriteAudit(ctx, sqlgen.InsertExternalLinkWriteAuditParams{
		AuditID: auditID, ActorID: write.ActorID, LinkID: write.LinkID, CommandID: write.CommandID,
		RequestID: requestID, ActionCode: action,
	})
	if err != nil {
		return fmt.Errorf("audit link write: %w", connectionError{cause: err})
	}

	var absent pgtype.UUID

	receipt := sqlgen.CompleteExternalLinkWriteParams{
		LinkID: write.LinkID, ActorID: write.ActorID, CommandID: write.CommandID,
		GlobalRevisionID: absent, LocaleRevisionID: absent,
	}
	if shared {
		receipt.GlobalRevisionID = write.RevisionID
	} else {
		receipt.LocaleRevisionID = write.RevisionID
	}

	updated, err := transaction.queries.CompleteExternalLinkWrite(ctx, receipt)
	if err != nil {
		return fmt.Errorf("complete link write: %w", connectionError{cause: err})
	}

	if updated != 1 {
		return errExternalLinkWriteStore
	}

	return nil
}
