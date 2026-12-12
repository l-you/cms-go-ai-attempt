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

func (transaction *postRestoreTransaction) AcceptPostRestore(
	ctx context.Context, actor identifier.ID, audit application.AuditContext, command content.PostRestore,
	fingerprint [32]byte,
) (application.PostRestoreReceipt, error) {
	target := command.Target()

	err := transaction.lockRestoreDraft(ctx, target)
	if err != nil {
		return application.PostRestoreReceipt{}, err
	}

	params, err := postRestoreWriteParams(actor, command)
	if err != nil {
		return application.PostRestoreReceipt{}, err
	}

	head, err := transaction.restorePostDraft(ctx, string(target.Locale), params)
	if err != nil {
		return application.PostRestoreReceipt{}, err
	}

	receipt := postRestoreReceiptParams(target, params, audit, fingerprint, head)

	err = transaction.queries.InsertPostRestoreReceipt(ctx, receipt)
	if err != nil {
		return application.PostRestoreReceipt{}, fmt.Errorf("insert restore receipt: %w", connectionError{cause: err})
	}

	return application.PostRestoreReceipt{
		PostID: target.PostID, Locale: target.Locale, SourceRevisionID: target.SourceRevisionID, Head: head,
	}, nil
}

func (transaction *postRestoreTransaction) lockRestoreDraft(
	ctx context.Context, target content.PostRestoreTarget,
) error {
	err := transaction.queries.LockExternalLinkWriteLocales(ctx)
	if err != nil {
		return fmt.Errorf("lock restore locale registry: %w", connectionError{cause: err})
	}

	postID := authorSQLUUID(target.PostID)

	_, err = transaction.queries.LockPostSearchProjection(ctx, postID)
	if errors.Is(err, pgx.ErrNoRows) {
		return application.ErrPostDraftNotFound
	}

	if err != nil {
		return fmt.Errorf("lock post to restore: %w", connectionError{cause: err})
	}

	var current pgtype.UUID

	if target.Locale == "" {
		current, err = transaction.queries.ReadLivePostSharedHead(ctx, postID)
	} else {
		current, err = transaction.queries.ReadLivePostDraftHead(ctx, sqlgen.ReadLivePostDraftHeadParams{
			PostID: postID, Locale: string(target.Locale),
		})
	}

	if errors.Is(err, pgx.ErrNoRows) {
		return application.ErrPostDraftNotFound
	}

	if err != nil {
		return fmt.Errorf("read current restore draft: %w", connectionError{cause: err})
	}

	if current != authorSQLUUID(target.ExpectedRevisionID) {
		return application.ErrPostDraftStale
	}

	return nil
}

func postRestoreWriteParams(
	actor identifier.ID, command content.PostRestore,
) (sqlgen.RestorePostSharedDraftParams, error) {
	var params sqlgen.RestorePostSharedDraftParams

	instant := time.Now()

	revision, err := identifier.NewV7(instant)
	if err != nil {
		return params, fmt.Errorf("generate restore revision ID: %w", err)
	}

	change, err := identifier.NewV7(instant)
	if err != nil {
		return params, fmt.Errorf("generate restore change ID: %w", err)
	}

	target := command.Target()

	return sqlgen.RestorePostSharedDraftParams{
		PostID: authorSQLUUID(target.PostID), ExpectedRevisionID: authorSQLUUID(target.ExpectedRevisionID),
		SourceRevisionID: authorSQLUUID(target.SourceRevisionID), RevisionID: authorSQLUUID(revision),
		ChangeID: authorSQLUUID(change), ActorID: authorSQLUUID(actor), CommandID: authorSQLUUID(command.CommandID()),
	}, nil
}

func (transaction *postRestoreTransaction) restorePostDraft(
	ctx context.Context, code string, params sqlgen.RestorePostSharedDraftParams,
) (application.MetadataHead, error) {
	var result sqlgen.RestorePostSharedDraftRow

	var err error

	if code == "" {
		result, err = transaction.queries.RestorePostSharedDraft(ctx, params)
	} else {
		var localized sqlgen.RestorePostTranslationDraftRow

		localized, err = transaction.queries.RestorePostTranslationDraft(ctx, sqlgen.RestorePostTranslationDraftParams{
			PostID: params.PostID, Locale: code, ExpectedRevisionID: params.ExpectedRevisionID,
			SourceRevisionID: params.SourceRevisionID, RevisionID: params.RevisionID,
			ChangeID: params.ChangeID, ActorID: params.ActorID, CommandID: params.CommandID,
		})
		result = sqlgen.RestorePostSharedDraftRow(localized)
	}

	if errors.Is(err, pgx.ErrNoRows) {
		return application.MetadataHead{}, application.ErrPostRestoreSourceUnavailable
	}

	if err != nil {
		return application.MetadataHead{}, fmt.Errorf("restore post draft: %w", connectionError{cause: err})
	}

	return authorReadHead(result.ID, result.Sequence)
}

func postRestoreReceiptParams(
	target content.PostRestoreTarget, params sqlgen.RestorePostSharedDraftParams, audit application.AuditContext,
	fingerprint [32]byte, head application.MetadataHead,
) sqlgen.InsertPostRestoreReceiptParams {
	var receipt sqlgen.InsertPostRestoreReceiptParams

	receipt.ActorID, receipt.CommandID, receipt.PostID = params.ActorID, params.CommandID, params.PostID
	receipt.ChangeID, receipt.Sequence = params.ChangeID, head.Version
	receipt.RequestHash, receipt.RequestID = fingerprint[:], audit.RequestID

	revision := authorSQLUUID(head.RevisionID)
	if target.Locale == "" {
		receipt.SharedSourceRevisionID, receipt.SharedRevisionID = params.SourceRevisionID, revision
	} else {
		receipt.Locale = pgtype.Text{String: string(target.Locale), Valid: true}
		receipt.LocaleSourceRevisionID, receipt.LocaleRevisionID = params.SourceRevisionID, revision
	}

	return receipt
}
