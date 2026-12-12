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

func (transaction *postCreationTransaction) AcceptPostCreation(
	ctx context.Context, actor identifier.ID, audit application.AuditContext, command content.PostCreation,
	fingerprint [32]byte, references []content.Reference,
) (application.PostCreationReceipt, error) {
	err := transaction.queries.LockExternalLinkWriteLocales(ctx)
	if err != nil {
		return application.PostCreationReceipt{}, fmt.Errorf("lock creation locales: %w", connectionError{cause: err})
	}

	params, err := initialPostWriteParams(actor, command, references)
	if err != nil {
		return application.PostCreationReceipt{}, err
	}

	created, err := transaction.queries.CreatePostInitial(ctx, params)
	if errors.Is(err, pgx.ErrNoRows) {
		return application.PostCreationReceipt{}, application.ErrPostDraftNotFound
	}

	if err != nil {
		return application.PostCreationReceipt{}, fmt.Errorf("create post: %w", connectionError{cause: err})
	}

	err = transaction.queries.InsertPostCreationReceipt(ctx, sqlgen.InsertPostCreationReceiptParams{
		ActorID: params.ActorID, CommandID: params.CommandID, RequestHash: fingerprint[:],
		PostID: created, Locale: params.Locale, ChangeID: params.ChangeID,
		GlobalRevisionID: params.GlobalRevisionID, RevisionID: params.RevisionID, RequestID: audit.RequestID,
	})
	if err != nil {
		return application.PostCreationReceipt{}, fmt.Errorf("insert creation receipt: %w", connectionError{cause: err})
	}

	return decodePostCreationReceipt(created, params.GlobalRevisionID, params.RevisionID, params.Locale)
}

func initialPostWriteParams(
	actor identifier.ID, command content.PostCreation, references []content.Reference,
) (sqlgen.CreatePostInitialParams, error) {
	var params sqlgen.CreatePostInitialParams

	instant := time.Now()

	destinations := [...]*pgtype.UUID{&params.PostID, &params.ChangeID, &params.GlobalRevisionID, &params.RevisionID}
	for _, destination := range destinations {
		generated, err := identifier.NewV7(instant)
		if err != nil {
			return params, fmt.Errorf("generate post creation ID: %w", err)
		}

		*destination = authorSQLUUID(generated)
	}

	input := command.Input()
	params.ActorID, params.CommandID = authorSQLUUID(actor), authorSQLUUID(command.CommandID())
	params.Locale, params.Slug = string(input.Translation.Locale()), input.Slug
	params.Title, params.Content = input.Translation.Title(), input.Translation.Markdown()
	params.SeoTitle = pgtype.Text{String: input.SEOTitle, Valid: input.SEOTitle != ""}
	params.SeoDescription = pgtype.Text{String: input.SEODescription, Valid: input.SEODescription != ""}
	params.SeoMediaID, params.AttachmentID = authorSQLUUID(input.SEOMediaID), authorSQLUUID(input.AttachmentID)
	params.AuthorIds, params.TagIds = postRelationUUIDs(input.AuthorIDs), postRelationUUIDs(input.TagIDs)
	params.TargetPostIds, params.ExternalLinkIds = draftReferenceTargets(references)

	return params, nil
}

func postRelationUUIDs(ids []identifier.ID) []pgtype.UUID {
	values := make([]pgtype.UUID, len(ids))
	for index, member := range ids {
		values[index] = authorSQLUUID(member)
	}

	return values
}
