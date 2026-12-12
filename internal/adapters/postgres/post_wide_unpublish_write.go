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

func (transaction *postWideUnpublishTransaction) AcceptPostWideUnpublish(
	ctx context.Context, actor identifier.ID, audit application.AuditContext, command content.PostWideUnpublish,
	fingerprint [32]byte,
) (application.PostWideUnpublishReceipt, error) {
	err := transaction.lockPostWideWithdrawal(ctx, authorSQLUUID(command.PostID()))
	if err != nil {
		return application.PostWideUnpublishReceipt{}, err
	}

	observed := command.ObservedLocales()

	rows, err := transaction.queries.UnpublishAllPostLocales(ctx, wideWithdrawalParams(command, observed))
	if err != nil {
		return application.PostWideUnpublishReceipt{}, fmt.Errorf("withdraw post: %w", connectionError{cause: err})
	}

	err = checkWideWithdrawalResult(observed, rows)
	if err != nil {
		return application.PostWideUnpublishReceipt{}, err
	}

	first := rows[0]

	err = transaction.recordWideWithdrawal(ctx, sqlgen.InsertPostWideUnpublishReceiptParams{
		PostID: authorSQLUUID(command.PostID()), WithdrawalID: first.WithdrawalID,
		ActorID: authorSQLUUID(actor), CommandID: authorSQLUUID(command.CommandID()), RequestHash: fingerprint[:],
		SharedRevisionID: authorSQLUUID(command.SharedRevisionID()), FirstPublishedAt: first.FirstPublishedAt,
		RequestID: audit.RequestID,
	}, int64(len(observed)))
	if err != nil {
		return application.PostWideUnpublishReceipt{}, err
	}

	return application.PostWideUnpublishReceipt{
		PostID: command.PostID(), SharedRevisionID: command.SharedRevisionID(),
		FirstPublishedAt: first.FirstPublishedAt.Time, Locales: observed,
	}, nil
}

func (transaction *postWideUnpublishTransaction) lockPostWideWithdrawal(ctx context.Context, post pgtype.UUID) error {
	err := transaction.queries.LockExternalLinkWriteLocales(ctx)
	if err != nil {
		return fmt.Errorf("lock whole-post locale registry: %w", connectionError{cause: err})
	}

	_, err = transaction.queries.LockLivePostForEditorialWrite(ctx, post)
	if errors.Is(err, pgx.ErrNoRows) {
		return application.ErrPostDraftNotFound
	}

	if err != nil {
		return fmt.Errorf("lock post for withdrawal: %w", connectionError{cause: err})
	}

	return nil
}

func wideWithdrawalParams(
	command content.PostWideUnpublish, observed []content.PublishedLocaleHead,
) sqlgen.UnpublishAllPostLocalesParams {
	params := sqlgen.UnpublishAllPostLocalesParams{
		PostID: authorSQLUUID(command.PostID()), ExpectedSharedRevisionID: authorSQLUUID(command.SharedRevisionID()),
		ExpectedLocales: make([]string, 0, len(observed)), ExpectedLocaleRevisionIds: make([]pgtype.UUID, 0, len(observed)),
	}
	for _, head := range observed {
		params.ExpectedLocales = append(params.ExpectedLocales, string(head.Locale))
		params.ExpectedLocaleRevisionIds = append(params.ExpectedLocaleRevisionIds, authorSQLUUID(head.RevisionID))
	}

	return params
}

func checkWideWithdrawalResult(observed []content.PublishedLocaleHead, rows []sqlgen.UnpublishAllPostLocalesRow) error {
	if len(rows) == 0 {
		return application.ErrPostDraftStale
	}

	first := rows[0]
	if len(rows) != len(observed) || !validWideWithdrawalFirst(first) {
		return errPostWideUnpublishStore
	}

	for index, row := range rows {
		head := observed[index]
		if row.Locale != string(head.Locale) || row.WithdrawnRevisionID != authorSQLUUID(head.RevisionID) ||
			row.WithdrawalID != first.WithdrawalID || row.FirstPublishedAt != first.FirstPublishedAt {
			return errPostWideUnpublishStore
		}
	}

	return nil
}

func validWideWithdrawalFirst(first sqlgen.UnpublishAllPostLocalesRow) bool {
	return first.WithdrawalID.Valid && first.FirstPublishedAt.Valid &&
		first.FirstPublishedAt.InfinityModifier == pgtype.Finite && !first.FirstPublishedAt.Time.IsZero()
}

func (transaction *postWideUnpublishTransaction) recordWideWithdrawal(
	ctx context.Context, receipt sqlgen.InsertPostWideUnpublishReceiptParams, expected int64,
) error {
	err := transaction.queries.InsertPostWideUnpublishReceipt(ctx, receipt)
	if err != nil {
		return fmt.Errorf("insert whole-post receipt: %w", connectionError{cause: err})
	}

	params := sqlgen.InsertPostWideUnpublishReceiptLocalesParams{
		PostID: receipt.PostID, WithdrawalID: receipt.WithdrawalID,
	}

	count, err := transaction.queries.InsertPostWideUnpublishReceiptLocales(ctx, params)
	if err != nil {
		return fmt.Errorf("insert whole-post receipt locales: %w", connectionError{cause: err})
	}

	if count != expected {
		return errPostWideUnpublishStore
	}

	return nil
}
