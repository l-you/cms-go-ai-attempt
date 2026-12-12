package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/identifier"
)

func (transaction *postUnpublishTransaction) AcceptPostUnpublish(
	ctx context.Context, actor identifier.ID, audit application.AuditContext, command content.PostUnpublish,
	fingerprint [32]byte,
) (application.PostUnpublishReceipt, error) {
	target := command.Target()
	params := sqlgen.UnpublishPostLocaleParams{
		PostID: authorSQLUUID(target.PostID), Locale: string(target.Locale),
		ExpectedSharedRevisionID:    authorSQLUUID(target.SharedRevisionID),
		ExpectedPublishedRevisionID: authorSQLUUID(target.LocaleRevisionID),
	}

	err := transaction.lockUnpublishHeads(ctx, params)
	if err != nil {
		return application.PostUnpublishReceipt{}, err
	}

	saved, err := transaction.queries.UnpublishPostLocale(ctx, params)
	if err != nil {
		return application.PostUnpublishReceipt{}, fmt.Errorf("withdraw post locale: %w", connectionError{cause: err})
	}

	err = transaction.queries.InsertPostUnpublishReceipt(ctx, sqlgen.InsertPostUnpublishReceiptParams{
		ActorID: authorSQLUUID(actor), CommandID: authorSQLUUID(command.CommandID()), RequestHash: fingerprint[:],
		PostID: params.PostID, Locale: params.Locale, SharedRevisionID: params.ExpectedSharedRevisionID,
		LocaleRevisionID: saved.UnpublishedRevisionID, FirstPublishedAt: saved.FirstPublishedAt,
		WithdrawalID: saved.WithdrawalID, RequestID: audit.RequestID,
	})
	if err != nil {
		return application.PostUnpublishReceipt{}, fmt.Errorf("write unpublish receipt: %w", connectionError{cause: err})
	}

	receipt, err := postPublishReceipt(params.PostID, params.ExpectedSharedRevisionID,
		saved.UnpublishedRevisionID, params.Locale, saved.FirstPublishedAt)

	return application.PostUnpublishReceipt(receipt), err
}

func (transaction *postUnpublishTransaction) lockUnpublishHeads(
	ctx context.Context, params sqlgen.UnpublishPostLocaleParams,
) error {
	err := transaction.queries.LockExternalLinkWriteLocales(ctx)
	if err != nil {
		return fmt.Errorf("lock unpublish locale registry: %w", connectionError{cause: err})
	}

	_, err = transaction.queries.LockPostSearchProjection(ctx, params.PostID)
	if errors.Is(err, pgx.ErrNoRows) {
		return application.ErrPostDraftNotFound
	}

	if err != nil {
		return fmt.Errorf("lock post to unpublish: %w", connectionError{cause: err})
	}

	heads, err := transaction.queries.ReadLivePostUnpublishHeads(ctx, sqlgen.ReadLivePostUnpublishHeadsParams{
		PostID: params.PostID, Locale: params.Locale,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return application.ErrPostDraftNotFound
	}

	if err != nil {
		return fmt.Errorf("read unpublish heads: %w", connectionError{cause: err})
	}

	if heads.SharedID != params.ExpectedSharedRevisionID || heads.LocaleID != params.ExpectedPublishedRevisionID {
		return application.ErrPostDraftStale
	}

	return nil
}
