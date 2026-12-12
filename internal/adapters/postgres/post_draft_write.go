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

func (transaction *postDraftTransaction) AcceptPostDraft(
	ctx context.Context, actor identifier.ID, audit application.AuditContext, command content.PostDraftCommand,
	fingerprint [32]byte, references []content.Reference,
) (application.PostDraftReceipt, error) {
	err := transaction.queries.LockExternalLinkWriteLocales(ctx)
	if err != nil {
		return application.PostDraftReceipt{}, fmt.Errorf("lock draft locale registry: %w", connectionError{cause: err})
	}

	params, err := postDraftWriteParams(actor, command, references)
	if err != nil {
		return application.PostDraftReceipt{}, err
	}

	saved, err := transaction.queries.AppendPostTranslationDraft(ctx, params)
	if errors.Is(err, pgx.ErrNoRows) {
		return application.PostDraftReceipt{}, transaction.missingDraft(ctx, params)
	}

	if err != nil {
		return application.PostDraftReceipt{}, fmt.Errorf("append draft: %w", connectionError{cause: err})
	}

	err = transaction.queries.InsertPostDraftReceipt(ctx, sqlgen.InsertPostDraftReceiptParams{
		ActorID: params.ActorID, CommandID: params.CommandID, RequestHash: fingerprint[:],
		PostID: params.PostID, Locale: params.Locale, ChangeID: params.ChangeID,
		RevisionID: saved.ID, Sequence: saved.Sequence, RequestID: pgtype.Text{String: audit.RequestID, Valid: true},
	})
	if err != nil {
		return application.PostDraftReceipt{}, fmt.Errorf("insert draft receipt: %w", connectionError{cause: err})
	}

	return postDraftReceipt(params.PostID, params.Locale, saved.ID, saved.Sequence)
}

func (transaction *postDraftTransaction) missingDraft(
	ctx context.Context, params sqlgen.AppendPostTranslationDraftParams,
) error {
	_, err := transaction.queries.ReadLivePostDraftHead(ctx, sqlgen.ReadLivePostDraftHeadParams{
		PostID: params.PostID, Locale: params.Locale,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return application.ErrPostDraftNotFound
	}

	if err != nil {
		return fmt.Errorf("read current draft: %w", connectionError{cause: err})
	}

	return application.ErrPostDraftStale
}

func postDraftWriteParams(
	actor identifier.ID, command content.PostDraftCommand, references []content.Reference,
) (sqlgen.AppendPostTranslationDraftParams, error) {
	var params sqlgen.AppendPostTranslationDraftParams

	instant := time.Now()

	revision, err := identifier.NewV7(instant)
	if err != nil {
		return params, fmt.Errorf("generate draft revision ID: %w", err)
	}

	change, err := identifier.NewV7(instant)
	if err != nil {
		return params, fmt.Errorf("generate draft change ID: %w", err)
	}

	input := command.Input()
	params.PostID, params.ExpectedRevisionID = authorSQLUUID(input.PostID), authorSQLUUID(input.ExpectedRevisionID)
	params.ActorID, params.CommandID = authorSQLUUID(actor), authorSQLUUID(command.CommandID())
	params.RevisionID, params.ChangeID = authorSQLUUID(revision), authorSQLUUID(change)
	params.Origin, params.SaveKind = 1, int16(input.SaveKind)
	params.Locale, params.Slug = string(input.Translation.Locale()), input.Slug
	params.Title, params.Content = input.Translation.Title(), input.Translation.Markdown()
	params.SeoTitle = pgtype.Text{String: input.SEOTitle, Valid: input.SEOTitle != ""}
	params.SeoDescription = pgtype.Text{String: input.SEODescription, Valid: input.SEODescription != ""}
	params.SeoMediaID = authorSQLUUID(input.SEOMediaID)
	params.TargetPostIds, params.ExternalLinkIds = draftReferenceTargets(references)

	return params, nil
}

func draftReferenceTargets(references []content.Reference) ([]pgtype.UUID, []pgtype.UUID) {
	posts, links := make([]pgtype.UUID, len(references)), make([]pgtype.UUID, len(references))

	for index, reference := range references {
		switch reference.Kind {
		case content.InternalPostReference:
			posts[index] = authorSQLUUID(reference.Target)
		case content.ExternalLinkReference:
			links[index] = authorSQLUUID(reference.Target)
		}
	}

	return posts, links
}
