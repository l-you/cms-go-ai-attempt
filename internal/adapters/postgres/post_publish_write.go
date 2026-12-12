package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/identifier"
)

func (transaction *postPublishTransaction) AcceptPostPublish(
	ctx context.Context, actor identifier.ID, audit application.AuditContext, command content.PostPublish,
	fingerprint [32]byte,
) (application.PostPublishReceipt, error) {
	target := command.Target()

	params := sqlgen.PublishPostPointersParams{
		PostID: authorSQLUUID(target.PostID), Locale: string(target.Locale),
		ExpectedSharedRevisionID: authorSQLUUID(target.SharedRevisionID),
		ExpectedLocaleRevisionID: authorSQLUUID(target.LocaleRevisionID),
		PublishShared:            target.Mode == content.PublishLocaleAndShared,
	}

	err := transaction.lockPublishHeads(ctx, params)
	if err != nil {
		return application.PostPublishReceipt{}, err
	}

	published, err := transaction.queries.PublishPostPointers(ctx, params)
	if err != nil {
		return application.PostPublishReceipt{}, postPublishPointerError(err)
	}

	scope := pgtype.Text{String: params.Locale, Valid: !params.PublishShared}

	err = refreshLockedPostSearch(ctx, transaction.queries, params.PostID, scope)
	if err != nil {
		return application.PostPublishReceipt{}, err
	}

	err = transaction.queries.InsertPostPublishReceipt(ctx, sqlgen.InsertPostPublishReceiptParams{
		ActorID: authorSQLUUID(actor), CommandID: authorSQLUUID(command.CommandID()), RequestHash: fingerprint[:],
		PostID: params.PostID, Locale: params.Locale, PublishMode: int16(target.Mode),
		ExpectedSharedRevisionID: params.ExpectedSharedRevisionID, SharedRevisionID: published.PublishedGlobalRevisionID,
		LocaleRevisionID: published.PublishedRevisionID, FirstPublishedAt: published.FirstPublishedAt,
		RequestID: audit.RequestID,
	})
	if err != nil {
		return application.PostPublishReceipt{}, fmt.Errorf("insert publish receipt: %w", connectionError{cause: err})
	}

	return postPublishReceipt(params.PostID, published.PublishedGlobalRevisionID, published.PublishedRevisionID,
		params.Locale, published.FirstPublishedAt)
}

func (transaction *postPublishTransaction) lockPublishHeads(
	ctx context.Context, params sqlgen.PublishPostPointersParams,
) error {
	err := transaction.queries.LockExternalLinkWriteLocales(ctx)
	if err != nil {
		return fmt.Errorf("lock publish locale registry: %w", connectionError{cause: err})
	}

	_, err = transaction.queries.LockPostSearchProjection(ctx, params.PostID)
	if errors.Is(err, pgx.ErrNoRows) {
		return application.ErrPostDraftNotFound
	}

	if err != nil {
		return fmt.Errorf("lock post to publish: %w", connectionError{cause: err})
	}

	heads, err := transaction.queries.ReadLivePostPublishHeads(ctx, sqlgen.ReadLivePostPublishHeadsParams{
		PostID: params.PostID, Locale: params.Locale,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return application.ErrPostDraftNotFound
	}

	if err != nil {
		return fmt.Errorf("read publish heads: %w", connectionError{cause: err})
	}

	if heads.SharedDraftID != params.ExpectedSharedRevisionID || heads.LocaleDraftID != params.ExpectedLocaleRevisionID {
		return application.ErrPostDraftStale
	}

	if !params.PublishShared && !heads.SharedPublished {
		return application.ErrPostPublishSharedRequired
	}

	return nil
}

func postPublishPointerError(cause error) error {
	failure, found := errors.AsType[*pgconn.PgError](cause)
	if found && failure.Code == "23503" && failure.ConstraintName == publishedExternalLinkTarget {
		return errors.Join(application.ErrPostPublishExternalLinkUnavailable, connectionError{cause: cause})
	}

	return fmt.Errorf("publish post heads: %w", connectionError{cause: cause})
}
