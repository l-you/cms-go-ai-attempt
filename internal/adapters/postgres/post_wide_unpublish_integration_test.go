//go:build integration

package postgres_test

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres"
	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
)

func TestPostWideUnpublishRequiresEveryObservedHeadAndRollsBack(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()

	fixture, english, _ := postPublishReceiptFixture(t)
	owner := fixture.database.connection
	ukrainian := seedPostSearchSecondLocale(ctx, t, owner, english)
	first := publishUnpublishFixture(ctx, t, owner, english)
	second := publishUnpublishFixture(ctx, t, owner, ukrainian)

	_, err := owner.Exec(ctx, "UPDATE public.locales SET enabled = false WHERE code = $1", ukrainian.Locale)
	require.NoError(t, err)
	assertWidePublicationIncludesDisabledLocale(ctx, t, fixture, first, second, english.PostID)

	partial := sqlgen.UnpublishAllPostLocalesParams{
		PostID: english.PostID, ExpectedSharedRevisionID: first.PublishedGlobalRevisionID,
		ExpectedLocales: []string{english.Locale}, ExpectedLocaleRevisionIds: []pgtype.UUID{first.PublishedRevisionID},
	}
	assertPostWideUnpublishStale(ctx, t, fixture, partial)

	complete := partial
	complete.ExpectedLocales = []string{english.Locale, ukrainian.Locale}
	complete.ExpectedLocaleRevisionIds = []pgtype.UUID{first.PublishedRevisionID, second.PublishedRevisionID}
	assertPostWideUnpublishResult(ctx, t, fixture, complete, false)
	assertPostSearchDocumentCount(ctx, t, owner, english.PostID, 2)
	assertPublicPostRoute(ctx, t, fixture, "restricted-post", "restricted-post", "Initial draft")

	assertPostWideUnpublishResult(ctx, t, fixture, complete, true)
	assertPostSearchDocumentCount(ctx, t, owner, english.PostID, 0)
	assertWideUnpublishRetainsPublicationFacts(ctx, t, owner, english.PostID, first)
	assertPublicPostRoute(ctx, t, fixture, "restricted-post", "", "")
}

func assertWidePublicationIncludesDisabledLocale(
	ctx context.Context, t *testing.T, fixture apiRoleFixture,
	first, second sqlgen.PublishPostPointersRow, postID pgtype.UUID,
) {
	t.Helper()

	reader := postgres.NewPostEditorReader(fixture.connection)
	publication, found, err := reader.FindPostPublication(ctx, restoreStoreFixtureID(t, postID))
	require.NoError(t, err)
	require.True(t, found)
	require.Len(t, publication.Locales, 2)
	require.Equal(t, restoreStoreFixtureID(t, first.PublishedGlobalRevisionID), publication.SharedRevisionID)
	require.Equal(t, restoreStoreFixtureID(t, first.PublishedRevisionID), publication.Locales[0].Head.RevisionID)
	require.Equal(t, restoreStoreFixtureID(t, second.PublishedRevisionID), publication.Locales[1].Head.RevisionID)
	require.True(t, publication.Locales[0].Enabled)
	require.False(t, publication.Locales[1].Enabled)
}

func assertWideUnpublishRetainsPublicationFacts(
	ctx context.Context, t *testing.T, owner *pgx.Conn, postID pgtype.UUID, first sqlgen.PublishPostPointersRow,
) {
	t.Helper()

	var shared pgtype.UUID

	var firstPublished pgtype.Timestamptz

	var retained, publicHeads int

	err := owner.QueryRow(ctx, `SELECT published_global_revision_id, first_published_at,
		(SELECT count(*) FROM public.post_slugs WHERE post_id = $1 AND is_retained),
		(SELECT count(*) FROM public.post_translations WHERE post_id = $1 AND published_revision_id IS NOT NULL)
		FROM public.posts WHERE id = $1`, postID).Scan(&shared, &firstPublished, &retained, &publicHeads)
	require.NoError(t, err)
	require.Equal(t, first.PublishedGlobalRevisionID, shared)
	require.Equal(t, first.FirstPublishedAt, firstPublished)
	require.Equal(t, 2, retained)
	require.Zero(t, publicHeads)

	var auditCount int

	err = owner.QueryRow(ctx, `SELECT count(*) FROM public.audit_events
		WHERE target_post_id = $1 AND operation_code = 18 AND action_code = 30 AND metadata = '{}'::jsonb`,
		postID).Scan(&auditCount)
	require.NoError(t, err)
	require.Equal(t, 1, auditCount)
}

func assertPostWideUnpublishStale(
	ctx context.Context, t *testing.T, fixture apiRoleFixture, params sqlgen.UnpublishAllPostLocalesParams,
) {
	t.Helper()

	transaction, err := fixture.connection.Begin(ctx)
	require.NoError(t, err)

	defer func() { _ = transaction.Rollback(context.WithoutCancel(ctx)) }()

	queries := lockPostWideUnpublishFixture(ctx, t, transaction, params.PostID)
	rows, err := queries.UnpublishAllPostLocales(ctx, params)
	require.NoError(t, err)
	require.Empty(t, rows)
	require.NoError(t, transaction.Rollback(ctx))
}

func lockPostWideUnpublishFixture(
	ctx context.Context, t *testing.T, transaction pgx.Tx, postID pgtype.UUID,
) *sqlgen.Queries {
	t.Helper()

	queries := sqlgen.New(transaction)
	require.NoError(t, queries.LockExternalLinkWriteLocales(ctx))
	_, err := queries.LockPostSearchProjection(ctx, postID)
	require.NoError(t, err)

	return queries
}

func assertPostWideUnpublishResult(
	ctx context.Context, t *testing.T, fixture apiRoleFixture,
	params sqlgen.UnpublishAllPostLocalesParams, commit bool,
) {
	t.Helper()

	transaction, err := fixture.connection.Begin(ctx)
	require.NoError(t, err)

	defer func() { _ = transaction.Rollback(context.WithoutCancel(ctx)) }()

	queries := lockPostWideUnpublishFixture(ctx, t, transaction, params.PostID)
	rows, err := queries.UnpublishAllPostLocales(ctx, params)
	require.NoError(t, err)
	require.Len(t, rows, len(params.ExpectedLocales))

	for index, row := range rows {
		require.Equal(t, params.ExpectedLocales[index], row.Locale)
		require.Equal(t, params.ExpectedLocaleRevisionIds[index], row.WithdrawnRevisionID)
	}

	if commit {
		insertWideReceipt(ctx, t, transaction, params, rows)

		for _, row := range rows {
			insertWideReceiptLocale(ctx, t, transaction, params.PostID, row)
		}

		require.NoError(t, transaction.Commit(ctx))

		return
	}

	require.NoError(t, transaction.Rollback(ctx))
}

func TestPostWideUnpublishRechecksHeadsAfterConcurrentPublication(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()

	fixture, input, _ := postPublishReceiptFixture(t)
	owner := fixture.database.connection
	published := publishUnpublishFixture(ctx, t, owner, input)
	input.ExpectedLocaleRevisionID = stageUnpublishedSearchDraft(t, sqlgen.New(owner), input)

	writer, err := owner.Begin(ctx)
	require.NoError(t, err)

	defer rollbackProvisionWriter(t, writer)

	_, err = sqlgen.New(writer).PublishPostPointers(ctx, input)
	require.NoError(t, err)

	withdrawal, err := fixture.connection.Begin(ctx)
	require.NoError(t, err)

	defer rollbackProvisionWriter(t, withdrawal)

	queries := sqlgen.New(withdrawal)
	require.NoError(t, queries.LockExternalLinkWriteLocales(ctx))

	params := sqlgen.UnpublishAllPostLocalesParams{
		PostID: input.PostID, ExpectedSharedRevisionID: published.PublishedGlobalRevisionID,
		ExpectedLocales: []string{input.Locale}, ExpectedLocaleRevisionIds: []pgtype.UUID{published.PublishedRevisionID},
	}
	result := make(chan int, 1)
	failure := make(chan error, 1)

	go func() {
		_, lockErr := queries.LockPostSearchProjection(ctx, input.PostID)
		if lockErr != nil {
			failure <- lockErr

			return
		}

		rows, queryErr := queries.UnpublishAllPostLocales(ctx, params)
		if queryErr != nil {
			failure <- queryErr

			return
		}

		result <- len(rows)
	}()

	pid := int64(fixture.connection.PgConn().PID())
	observer := apiRoleConnection(t, fixture.database.address)
	require.Eventually(t, func() bool {
		return jobFenceBackendBlocked(t, observer, pid)
	}, 3*time.Second, 10*time.Millisecond, "whole-post withdrawal waits for publication")

	require.NoError(t, writer.Commit(ctx))

	select {
	case err := <-failure:
		require.NoError(t, err)
	case count := <-result:
		require.Zero(t, count)
	case <-ctx.Done():
		require.NoError(t, ctx.Err())
	}

	require.NoError(t, withdrawal.Commit(ctx))
	assertPublicPostRoute(ctx, t, fixture, "pending-search", "pending-search", "Unpublished material")
}
