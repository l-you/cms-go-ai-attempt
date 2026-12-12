//go:build integration

package postgres_test

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
)

func TestPostWideUnpublishIncompleteReceiptRollsBackAllLocales(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()

	fixture, english, _ := postPublishReceiptFixture(t)
	owner := fixture.database.connection
	ukrainian := seedPostSearchSecondLocale(ctx, t, owner, english)
	first := publishUnpublishFixture(ctx, t, owner, english)
	second := publishUnpublishFixture(ctx, t, owner, ukrainian)

	params := sqlgen.UnpublishAllPostLocalesParams{
		PostID: english.PostID, ExpectedSharedRevisionID: first.PublishedGlobalRevisionID,
		ExpectedLocales:           []string{english.Locale, ukrainian.Locale},
		ExpectedLocaleRevisionIds: []pgtype.UUID{first.PublishedRevisionID, second.PublishedRevisionID},
	}
	assertWideReceiptCommitRejected(ctx, t, fixture, params, 0, "post_translations_wide_withdrawal_receipt")
	assertWideReceiptCommitRejected(ctx, t, fixture, params, 1, "post_wide_unpublish_receipt_provenance")
	assertPostSearchDocumentCount(ctx, t, owner, params.PostID, 2)
	assertPublicPostRoute(ctx, t, fixture, "restricted-post", "restricted-post", "Initial draft")

	var count int

	err := owner.QueryRow(ctx, "SELECT count(*) FROM public.audit_events WHERE operation_code = 18").Scan(&count)
	require.NoError(t, err)
	require.Zero(t, count)
}

func assertWideReceiptCommitRejected(
	ctx context.Context, t *testing.T, fixture apiRoleFixture, params sqlgen.UnpublishAllPostLocalesParams,
	items int, constraint string,
) {
	t.Helper()

	transaction, err := fixture.connection.Begin(ctx)
	require.NoError(t, err)

	defer func() { _ = transaction.Rollback(context.WithoutCancel(ctx)) }()

	queries := lockPostWideUnpublishFixture(ctx, t, transaction, params.PostID)
	rows, err := queries.UnpublishAllPostLocales(ctx, params)
	require.NoError(t, err)
	require.Len(t, rows, 2)

	if items != 0 {
		insertWideReceipt(ctx, t, transaction, params, rows)

		for _, row := range rows[:items] {
			insertWideReceiptLocale(ctx, t, transaction, params.PostID, row)
		}
	}

	var failure *pgconn.PgError

	require.ErrorAs(t, transaction.Commit(ctx), &failure)
	require.Equal(t, constraint, failure.ConstraintName)
}

func insertWideReceipt(
	ctx context.Context, t *testing.T, transaction pgx.Tx, params sqlgen.UnpublishAllPostLocalesParams,
	rows []sqlgen.UnpublishAllPostLocalesRow,
) {
	t.Helper()

	_, err := transaction.Exec(ctx, `INSERT INTO public.post_wide_unpublish_receipts (
		actor_id, command_id, request_hash, post_id, shared_revision_id, first_published_at,
		withdrawal_id, locale_count, request_id
	) VALUES ($1, gen_random_uuid(), $2, $3, $4, $5, $6, $7, 'whole-post-test')`,
		acceptanceActorID, make([]byte, 32), params.PostID, params.ExpectedSharedRevisionID,
		rows[0].FirstPublishedAt, rows[0].WithdrawalID, len(rows))
	require.NoError(t, err)
}

func insertWideReceiptLocale(
	ctx context.Context, t *testing.T, transaction pgx.Tx, postID pgtype.UUID,
	row sqlgen.UnpublishAllPostLocalesRow,
) {
	t.Helper()

	_, err := transaction.Exec(ctx, `INSERT INTO public.post_wide_unpublish_receipt_locales (
		post_id, withdrawal_id, locale, locale_revision_id
	) VALUES ($1, $2, $3, $4)`, postID, row.WithdrawalID, row.Locale, row.WithdrawnRevisionID)
	require.NoError(t, err)
}

func TestPostWideUnpublishReceiptKeepsHistoricalAutosave(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()

	fixture, input, _ := postPublishReceiptFixture(t)
	owner := fixture.database.connection

	var absent pgtype.UUID

	input.ExpectedLocaleRevisionID = appendRetentionAutosaves(ctx, t, owner, input.PostID,
		input.ExpectedLocaleRevisionID, 1, absent)
	published := publishUnpublishFixture(ctx, t, owner, input)
	assertPostWideUnpublishResult(ctx, t, fixture, sqlgen.UnpublishAllPostLocalesParams{
		PostID: input.PostID, ExpectedSharedRevisionID: published.PublishedGlobalRevisionID,
		ExpectedLocales: []string{input.Locale}, ExpectedLocaleRevisionIds: []pgtype.UUID{published.PublishedRevisionID},
	}, true)

	input.ExpectedLocaleRevisionID = appendRetentionAutosaves(ctx, t, owner, input.PostID,
		input.ExpectedLocaleRevisionID, 51, absent)
	publishUnpublishFixture(ctx, t, owner, input)

	var removed int

	err := owner.QueryRow(ctx, prunePostAutosavesSQL, input.PostID, input.Locale, 100).Scan(&removed)
	require.NoError(t, err)
	require.Equal(t, 1, removed)

	historical, err := sqlgen.New(owner).ReadPostLocaleHistorySnapshot(ctx, sqlgen.ReadPostLocaleHistorySnapshotParams{
		PostID: input.PostID, Locale: input.Locale, RevisionID: published.PublishedRevisionID,
	})
	require.NoError(t, err)
	require.EqualValues(t, 2, historical.Sequence)
}
