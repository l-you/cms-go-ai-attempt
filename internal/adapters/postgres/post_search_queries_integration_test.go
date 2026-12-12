//go:build integration

package postgres_test

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
)

func TestPostSearchProjectionQueriesUsePublishedPointers(t *testing.T) {
	t.Parallel()

	fixture, input, _ := postPublishReceiptFixture(t)
	ctx := t.Context()
	conn := fixture.database.connection
	scope := sqlgen.LoadPostSearchSourcesParams{
		PostID: input.PostID, Locale: pgtype.Text{String: input.Locale, Valid: true},
	}
	sources, err := sqlgen.New(conn).LoadPostSearchSources(ctx, scope)
	require.NoError(t, err)
	require.Empty(t, sources)

	transaction, err := conn.Begin(ctx)
	require.NoError(t, err)

	defer rollbackProvisionWriter(t, transaction)

	queries := sqlgen.New(transaction)
	_, err = queries.PublishPostPointers(ctx, input)
	require.NoError(t, err)

	row := publishedPostSearchFixture(t, queries, scope)
	require.Equal(t, input.ExpectedSharedRevisionID, row.SharedRevisionID)
	require.Equal(t, input.ExpectedLocaleRevisionID, row.LocaleRevisionID)
	input.ExpectedLocaleRevisionID = stageUnpublishedSearchDraft(t, queries, input)
	require.Equal(t, row, publishedPostSearchFixture(t, queries, scope))

	write := sqlgen.StorePostSearchDocumentParams{
		PostID: input.PostID, Locale: input.Locale, SharedRevisionID: row.SharedRevisionID,
		LocaleRevisionID: input.ExpectedLocaleRevisionID, BodyText: "unpublished",
	}
	count, err := queries.StorePostSearchDocument(ctx, write)
	require.NoError(t, err)
	require.Zero(t, count)

	write.LocaleRevisionID, write.BodyText = row.LocaleRevisionID, row.Markdown
	count, err = queries.StorePostSearchDocument(ctx, write)
	require.NoError(t, err)
	require.EqualValues(t, 1, count)
	assertPostSearchDocumentCount(ctx, t, transaction, input.PostID, 1)

	require.NoError(t, transaction.Rollback(ctx))
	assertPostSearchDocumentCount(ctx, t, conn, input.PostID, 0)
	assertPublishedLocale(ctx, t, fixture, input, false)
}

func publishedPostSearchFixture(
	t *testing.T, queries *sqlgen.Queries, scope sqlgen.LoadPostSearchSourcesParams,
) sqlgen.LoadPostSearchSourcesRow {
	t.Helper()

	sources, err := queries.LoadPostSearchSources(t.Context(), scope)
	require.NoError(t, err)
	require.Len(t, sources, 1)
	require.Equal(t, "Initial draft", sources[0].Markdown)

	return sources[0]
}

func stageUnpublishedSearchDraft(
	t *testing.T, queries *sqlgen.Queries, input sqlgen.PublishPostPointersParams,
) pgtype.UUID {
	t.Helper()

	var draftID, changeID, commandID pgtype.UUID

	require.NoError(t, draftID.Scan("019f3850-0010-7000-8000-000000000001"))
	require.NoError(t, changeID.Scan("019f3850-0010-7000-8000-000000000002"))
	require.NoError(t, commandID.Scan("019f3850-0010-7000-8000-000000000003"))

	var (
		actorID, noSEOImage pgtype.UUID
		noSEOText           pgtype.Text
	)

	require.NoError(t, actorID.Scan(acceptanceActorID))
	_, err := queries.AppendPostTranslationDraft(t.Context(), sqlgen.AppendPostTranslationDraftParams{
		PostID: input.PostID, Locale: input.Locale, ExpectedRevisionID: input.ExpectedLocaleRevisionID,
		RevisionID: draftID, ChangeID: changeID, CommandID: commandID, ActorID: actorID,
		Title: "Pending", Content: "Unpublished material", Slug: "pending-search",
		SeoTitle: noSEOText, SeoDescription: noSEOText, SeoMediaID: noSEOImage,
		TargetPostIds: []pgtype.UUID{}, ExternalLinkIds: []pgtype.UUID{}, Origin: 1, SaveKind: 2,
	})
	require.NoError(t, err)

	return draftID
}

func assertPostSearchDocumentCount(
	ctx context.Context, t *testing.T, database sqlgen.DBTX, postID pgtype.UUID, expected int64,
) {
	t.Helper()

	var count int64

	err := database.QueryRow(ctx, `SELECT count(*) FROM public.search_documents
		WHERE subject_kind = 1 AND subject_id = $1`, postID).Scan(&count)
	require.NoError(t, err)
	require.Equal(t, expected, count)
}

func TestPostSearchProjectionQueriesScopeAndPrune(t *testing.T) {
	t.Parallel()

	fixture, english, _ := postPublishReceiptFixture(t)
	ctx := t.Context()
	conn := fixture.database.connection
	ukrainian := seedPostSearchSecondLocale(ctx, t, conn, english)
	transaction, err := conn.Begin(ctx)
	require.NoError(t, err)

	defer rollbackProvisionWriter(t, transaction)

	queries := sqlgen.New(transaction)
	_, err = queries.PublishPostPointers(ctx, english)
	require.NoError(t, err)
	_, err = queries.PublishPostPointers(ctx, ukrainian)
	require.NoError(t, err)
	assertPostSearchScope(t, queries, english.PostID, english.Locale, ukrainian.Locale)
	require.NoError(t, transaction.Commit(ctx))
	assertPostSearchDocumentCount(ctx, t, conn, english.PostID, 2)

	_, err = conn.Exec(ctx, "UPDATE public.locales SET enabled = false WHERE code = $1", ukrainian.Locale)
	require.NoError(t, err)
	transaction, err = conn.Begin(ctx)
	require.NoError(t, err)

	defer rollbackProvisionWriter(t, transaction)

	_, err = transaction.Exec(ctx, "SELECT id FROM public.posts WHERE id = $1 FOR UPDATE", english.PostID)
	require.NoError(t, err)
	assertPostSearchPrune(t, sqlgen.New(transaction), english)
	require.NoError(t, transaction.Commit(ctx))
	assertPostSearchDocumentCount(ctx, t, conn, english.PostID, 1)
}

func seedPostSearchSecondLocale(
	ctx context.Context, t *testing.T, database sqlgen.DBTX, input sqlgen.PublishPostPointersParams,
) sqlgen.PublishPostPointersParams {
	t.Helper()

	input.Locale, input.PublishShared = schemaAuthorUkrainian, false
	err := database.QueryRow(ctx, `WITH revision AS (
		INSERT INTO public.post_translation_revisions (
			id, post_id, locale, change_id, sequence, title, content, slug, reference_count, seo_title, seo_description
		)
		SELECT uuidv7(), post_id, $2, change_id, 1, 'Комета', 'Видимий **текст**', 'projection-uk', 0, 'Тема', 'Опис'
		FROM public.post_global_revisions WHERE post_id = $1 AND id = $3
		RETURNING id, post_id, locale
	)
	INSERT INTO public.post_translations (post_id, locale, draft_sequence, draft_revision_id)
	SELECT post_id, locale, 1, id FROM revision
	RETURNING draft_revision_id`, input.PostID, input.Locale, input.ExpectedSharedRevisionID).
		Scan(&input.ExpectedLocaleRevisionID)
	require.NoError(t, err)

	return input
}

func assertPostSearchScope(
	t *testing.T, queries *sqlgen.Queries, postID pgtype.UUID, english, ukrainian string,
) {
	t.Helper()

	ctx := t.Context()
	scope := sqlgen.LoadPostSearchSourcesParams{PostID: postID, Locale: pgtype.Text{String: ukrainian, Valid: true}}
	sources, err := queries.LoadPostSearchSources(ctx, scope)
	require.NoError(t, err)
	require.Len(t, sources, 1)
	require.Equal(t, ukrainian, sources[0].Locale)

	scope.Locale = pgtype.Text{String: "", Valid: false}
	sources, err = queries.LoadPostSearchSources(ctx, scope)
	require.NoError(t, err)
	require.Len(t, sources, 2)
	require.Equal(t, english, sources[0].Locale)
	require.Equal(t, ukrainian, sources[1].Locale)
	require.Equal(t, sources[0].SharedRevisionID, sources[1].SharedRevisionID)

	for _, source := range sources {
		count, err := queries.StorePostSearchDocument(ctx, sqlgen.StorePostSearchDocumentParams{
			PostID: postID, Locale: source.Locale, SharedRevisionID: source.SharedRevisionID,
			LocaleRevisionID: source.LocaleRevisionID, BodyText: source.Markdown,
		})
		require.NoError(t, err)
		require.EqualValues(t, 1, count)
	}
}

func assertPostSearchPrune(t *testing.T, queries *sqlgen.Queries, input sqlgen.PublishPostPointersParams) {
	t.Helper()

	ctx := t.Context()
	scope := sqlgen.PrunePostSearchDocumentsParams{
		PostID: input.PostID, Locale: pgtype.Text{String: input.Locale, Valid: true},
	}
	count, err := queries.PrunePostSearchDocuments(ctx, scope)
	require.NoError(t, err)
	require.Zero(t, count)

	scope.Locale = pgtype.Text{String: "", Valid: false}
	count, err = queries.PrunePostSearchDocuments(ctx, scope)
	require.NoError(t, err)
	require.EqualValues(t, 1, count)
}
