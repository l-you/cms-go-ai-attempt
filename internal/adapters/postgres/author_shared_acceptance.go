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
	authorSharedEditedAudit   int16 = 8
	authorSharedRestoredAudit int16 = 9
	authorRetiredAudit        int16 = 10
)

func (transaction *authorSharedTransaction) AcceptAuthorShared(
	ctx context.Context, actor identifier.ID, audit application.AuditContext,
	command content.AuthorSharedCommand, fingerprint [32]byte,
) (application.AuthorSharedReceipt, error) {
	metadataAction, auditAction := authorSharedActions(command.Action())

	parameters, auditID, err := authorSharedParameters(actor, command, metadataAction)
	if err != nil {
		return application.AuthorSharedReceipt{}, err
	}

	err = transaction.queries.ClaimAuthorShared(ctx, sqlgen.ClaimAuthorSharedParams{
		ActorID: parameters.ActorID, CommandID: parameters.CommandID, RequestHash: fingerprint[:],
	})
	if err != nil {
		return application.AuthorSharedReceipt{}, fmt.Errorf("claim shared author: %w", connectionError{cause: err})
	}

	row, err := transaction.queries.SaveAuthorSharedRevision(ctx, parameters)
	if errors.Is(err, pgx.ErrNoRows) && command.Action() == content.AuthorSharedRestore {
		return application.AuthorSharedReceipt{}, application.ErrAuthorSharedSource
	}

	if err != nil {
		return application.AuthorSharedReceipt{}, authorWriteError("save shared author", err)
	}

	err = transaction.completeAuthorShared(ctx, row, sqlgen.InsertAuthorSharedAuditParams{
		AuditID: auditID, ActorID: parameters.ActorID, ActionCode: auditAction, AuthorID: parameters.AuthorID,
		CommandID: parameters.CommandID, RequestID: audit.RequestID,
	})
	if err != nil {
		return application.AuthorSharedReceipt{}, err
	}

	head, err := authorReadHead(row.RevisionID, row.RowVersion)

	return application.AuthorSharedReceipt{
		AuthorID: command.Target().AuthorID, State: application.AuthorSharedState{Head: head, Retired: row.Retired},
	}, err
}

func (transaction *authorSharedTransaction) completeAuthorShared(
	ctx context.Context, row sqlgen.SaveAuthorSharedRevisionRow, audit sqlgen.InsertAuthorSharedAuditParams,
) error {
	if !row.Unchanged {
		err := transaction.writeAuthorSharedEffects(ctx, audit)
		if err != nil {
			return err
		}
	}

	updated, err := transaction.queries.CompleteAuthorShared(ctx, sqlgen.CompleteAuthorSharedParams{
		ActorID: audit.ActorID, CommandID: audit.CommandID, AuthorID: audit.AuthorID,
		RevisionID: row.RevisionID, Unchanged: row.Unchanged,
	})
	if err != nil {
		return fmt.Errorf("complete shared author: %w", connectionError{cause: err})
	}

	if updated != 1 {
		return errAuthorSharedStore
	}

	return nil
}

func (transaction *authorSharedTransaction) writeAuthorSharedEffects(
	ctx context.Context, audit sqlgen.InsertAuthorSharedAuditParams,
) error {
	var allLocales pgtype.Text

	_, err := transaction.queries.RefreshAuthorSearchDocument(ctx, sqlgen.RefreshAuthorSearchDocumentParams{
		AuthorID: audit.AuthorID, Locale: allLocales,
	})
	if err != nil {
		return fmt.Errorf("refresh shared author search: %w", connectionError{cause: err})
	}

	err = transaction.queries.InsertAuthorSharedAudit(ctx, audit)
	if err != nil {
		return fmt.Errorf("insert shared author audit: %w", connectionError{cause: err})
	}

	return nil
}

func authorSharedParameters(
	actor identifier.ID, command content.AuthorSharedCommand, metadataAction int16,
) (sqlgen.SaveAuthorSharedRevisionParams, pgtype.UUID, error) {
	target, profile := command.Target(), command.Profile()

	var missing pgtype.UUID

	parameters := sqlgen.SaveAuthorSharedRevisionParams{
		AuthorID: authorSQLUUID(target.AuthorID), ExpectedRevisionID: authorSQLUUID(target.ExpectedRevisionID),
		ExpectedVersion: target.ExpectedVersion, Slug: profile.Slug(), UserID: authorSQLUUID(profile.UserID()),
		AvatarID: authorSQLUUID(profile.AvatarID()), ActionCode: metadataAction,
		SourceRevisionID: authorSQLUUID(command.SourceRevisionID()), RevisionID: missing, ChangeID: missing,
		ActorID: authorSQLUUID(actor), CommandID: authorSQLUUID(command.CommandID()),
	}
	now := time.Now()
	auditID := missing

	for _, destination := range []*pgtype.UUID{&parameters.RevisionID, &parameters.ChangeID, &auditID} {
		id, err := identifier.NewV7(now)
		if err != nil {
			return sqlgen.SaveAuthorSharedRevisionParams{}, missing, fmt.Errorf("generate shared author identity: %w", err)
		}

		*destination = authorSQLUUID(id)
	}

	return parameters, auditID, nil
}

func authorSharedActions(action content.AuthorSharedAction) (int16, int16) {
	switch action {
	case content.AuthorSharedEdit:
		return int16(application.MetadataUpdate), authorSharedEditedAudit
	case content.AuthorSharedRestore:
		return int16(application.MetadataRestore), authorSharedRestoredAudit
	case content.AuthorSharedRetire:
		return int16(application.MetadataDelete), authorRetiredAudit
	default:
		return 0, 0
	}
}
