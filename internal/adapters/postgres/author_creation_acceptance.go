package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/identifier"
)

func (transaction *authorCreationTransaction) AcceptAuthorCreation(
	ctx context.Context, actor identifier.ID, audit application.AuditContext,
	request content.AuthorCreation, fingerprint [32]byte,
) (application.AuthorCreationReceipt, error) {
	parameters, auditID, err := authorCreationParameters(actor, request)
	if err != nil {
		return application.AuthorCreationReceipt{}, err
	}

	err = transaction.queries.ClaimAuthorCreation(ctx, sqlgen.ClaimAuthorCreationParams{
		ActorID: parameters.ActorID, CommandID: parameters.CommandID, RequestHash: fingerprint[:],
	})
	if err != nil {
		return application.AuthorCreationReceipt{}, fmt.Errorf("claim author creation: %w", connectionError{cause: err})
	}

	created, err := transaction.queries.CreateAuthorWithInitialTranslation(ctx, parameters)
	if err != nil {
		return application.AuthorCreationReceipt{}, authorWriteError("insert author creation", err)
	}

	err = transaction.completeAuthorCreation(ctx, parameters, created, auditID, audit.RequestID)
	if err != nil {
		return application.AuthorCreationReceipt{}, err
	}

	return authorCreationReceipt(created.AuthorID, created.GlobalRevisionID, created.LocaleRevisionID)
}

func (transaction *authorCreationTransaction) completeAuthorCreation(
	ctx context.Context, parameters sqlgen.CreateAuthorWithInitialTranslationParams,
	created sqlgen.CreateAuthorWithInitialTranslationRow, auditID pgtype.UUID, requestID string,
) error {
	err := transaction.queries.InsertInitialAuthorSearchDocument(ctx, sqlgen.InsertInitialAuthorSearchDocumentParams{
		GlobalRevisionID: created.GlobalRevisionID, LocaleRevisionID: created.LocaleRevisionID,
	})
	if err != nil {
		return fmt.Errorf("insert initial author search document: %w", connectionError{cause: err})
	}

	err = transaction.queries.InsertAuthorCreationAudit(ctx, sqlgen.InsertAuthorCreationAuditParams{
		AuditID: auditID, ActorID: parameters.ActorID, AuthorID: created.AuthorID,
		CommandID: parameters.CommandID, RequestID: requestID,
	})
	if err != nil {
		return fmt.Errorf("insert author creation audit: %w", connectionError{cause: err})
	}

	updated, err := transaction.queries.CompleteAuthorCreation(ctx, sqlgen.CompleteAuthorCreationParams{
		ActorID: parameters.ActorID, CommandID: parameters.CommandID, AuthorID: created.AuthorID,
		GlobalRevisionID: created.GlobalRevisionID, LocaleRevisionID: created.LocaleRevisionID,
	})
	if err != nil {
		return fmt.Errorf("complete author creation: %w", connectionError{cause: err})
	}

	if updated != 1 {
		return errAuthorCreationStore
	}

	return nil
}

func authorCreationParameters(
	actor identifier.ID, request content.AuthorCreation,
) (sqlgen.CreateAuthorWithInitialTranslationParams, pgtype.UUID, error) {
	profile, localized := request.Profile(), request.Translation()
	bio, hasBio := localized.Bio()

	var missing pgtype.UUID

	parameters := sqlgen.CreateAuthorWithInitialTranslationParams{
		ActorID: authorSQLUUID(actor), CommandID: authorSQLUUID(request.CommandID()),
		UserID: authorSQLUUID(profile.UserID()), AvatarID: authorSQLUUID(profile.AvatarID()),
		Slug: profile.Slug(), Locale: string(localized.Locale()), Name: localized.Name(),
		Bio: pgtype.Text{String: bio, Valid: hasBio}, AuthorID: missing, ChangeID: missing,
		GlobalRevisionID: missing, LocaleRevisionID: missing,
	}
	now := time.Now()
	auditID := missing

	for _, target := range []*pgtype.UUID{&parameters.AuthorID, &parameters.ChangeID,
		&parameters.GlobalRevisionID, &parameters.LocaleRevisionID, &auditID} {
		id, err := identifier.NewV7(now)
		if err != nil {
			return sqlgen.CreateAuthorWithInitialTranslationParams{}, missing, fmt.Errorf("generate author identity: %w", err)
		}

		*target = authorSQLUUID(id)
	}

	return parameters, auditID, nil
}

func authorWriteError(operation string, cause error) error {
	databaseError, found := errors.AsType[*pgconn.PgError](cause)
	if found {
		switch databaseError.ConstraintName {
		case "post_global_revision_authors_live_target_fk":
			return errors.Join(application.ErrAuthorSharedReferenced, connectionError{cause: cause})
		case "authors_slug_key":
			return errors.Join(application.ErrAuthorSlugTaken, connectionError{cause: cause})
		case "authors_user_id_fkey", "authors_avatar_available_fk",
			"author_revisions_user_id_fkey", "author_revisions_avatar_available_fk":
			return errors.Join(application.ErrAuthorReferenceUnavailable, connectionError{cause: cause})
		}
	}

	return fmt.Errorf("%s: %w", operation, connectionError{cause: cause})
}
