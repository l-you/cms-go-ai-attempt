//go:build integration

package postgres_test

import (
	"fmt"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
)

func TestRestorePostTranslationSQLCopiesRetainedSnapshot(t *testing.T) {
	t.Parallel()

	fixture, post, _ := postPublishReceiptFixture(t)
	ctx := t.Context()
	owner := fixture.database.connection
	otherLocale := seedPostSearchSecondLocale(ctx, t, owner, post)
	historical := savePostRestoreSource(t, fixture, post)
	post.ExpectedLocaleRevisionID = historical.RevisionID
	published, err := sqlgen.New(owner).PublishPostPointers(ctx, post)
	require.NoError(t, err)

	transaction, err := owner.Begin(ctx)
	require.NoError(t, err)

	defer rollbackProvisionWriter(t, transaction)

	queries := sqlgen.New(transaction)
	current := stageUnpublishedSearchDraft(t, queries, post)
	proposed := draftSQLParams(ctx, t, transaction, post.PostID.String(), current.String())
	restore := sqlgen.RestorePostTranslationDraftParams{
		PostID: post.PostID, Locale: post.Locale, ExpectedRevisionID: post.ExpectedLocaleRevisionID,
		SourceRevisionID: historical.RevisionID, RevisionID: proposed.RevisionID,
		ChangeID: proposed.ChangeID, ActorID: proposed.ActorID, CommandID: proposed.CommandID,
	}
	_, err = queries.RestorePostTranslationDraft(ctx, restore)
	require.ErrorIs(t, err, pgx.ErrNoRows)

	restore.ExpectedRevisionID, restore.SourceRevisionID = current, otherLocale.ExpectedLocaleRevisionID
	_, err = queries.RestorePostTranslationDraft(ctx, restore)
	require.ErrorIs(t, err, pgx.ErrNoRows)

	restore.SourceRevisionID = historical.RevisionID
	result, err := queries.RestorePostTranslationDraft(ctx, restore)
	require.NoError(t, err)
	require.Equal(t, proposed.RevisionID, result.ID)
	require.EqualValues(t, 4, result.Sequence)
	require.NoError(t, transaction.Commit(ctx))

	assertRestoredPostTranslation(t, owner, historical, result.ID)
	assertRestoreKeepsPublication(t, owner, post, result.ID, published)
}

func savePostRestoreSource(
	t *testing.T, fixture apiRoleFixture, input sqlgen.PublishPostPointersParams,
) sqlgen.AppendPostTranslationDraftParams {
	t.Helper()

	ctx := t.Context()
	image := insertEditorAttachment(t, fixture)
	transaction, err := fixture.database.connection.Begin(ctx)
	require.NoError(t, err)

	defer rollbackProvisionWriter(t, transaction)

	params := draftSQLParams(ctx, t, transaction, input.PostID.String(), input.ExpectedLocaleRevisionID.String())
	params.SeoTitle = pgtype.Text{String: "Historical SEO", Valid: true}
	params.SeoMediaID = image
	external, err := insertExternalLinkSchema(ctx, transaction, "https://example.test/post-restore-source")
	require.NoError(t, err)

	params.Content = fmt.Sprintf("[source](micro_post://%s) [ref](external_link://%s)", input.PostID, external.linkID)

	var absent pgtype.UUID

	params.TargetPostIds = []pgtype.UUID{input.PostID, absent}
	params.ExternalLinkIds = []pgtype.UUID{absent, external.linkID}

	result, err := sqlgen.New(transaction).AppendPostTranslationDraft(ctx, params)
	require.NoError(t, err)
	require.Equal(t, params.RevisionID, result.ID)
	require.NoError(t, transaction.Commit(ctx))

	return params
}

func assertRestoredPostTranslation(
	t *testing.T, owner *pgx.Conn, source sqlgen.AppendPostTranslationDraftParams, restored pgtype.UUID,
) {
	t.Helper()

	ctx := t.Context()
	queries := sqlgen.New(owner)
	row, err := queries.ReadPostLocaleHistorySnapshot(ctx, sqlgen.ReadPostLocaleHistorySnapshotParams{
		PostID: source.PostID, Locale: source.Locale, RevisionID: restored,
	})
	require.NoError(t, err)
	require.Equal(t, source.RevisionID, row.SourceRevisionID)
	require.Equal(t, source.Title, row.Title)
	require.Equal(t, source.Content, row.Markdown)
	require.Equal(t, source.Slug, row.Slug)
	require.Equal(t, source.SeoTitle, row.SeoTitle)
	require.Equal(t, source.SeoMediaID, row.SeoMediaID)

	links, err := queries.ListPostRevisionLinks(ctx, restored)
	require.NoError(t, err)
	require.Len(t, links, 2)
	require.Equal(t, source.PostID, links[0].TargetPostID)
	require.EqualValues(t, 1, links[1].Position)
	require.Equal(t, source.ExternalLinkIds[1], links[1].ExternalLinkID)

	var sourceChange pgtype.UUID

	err = owner.QueryRow(ctx, `SELECT change.source_change_id FROM public.post_changes AS change
		JOIN public.post_translation_revisions AS revision ON revision.change_id = change.id
		WHERE revision.id = $1 AND change.save_kind = 3`, restored).Scan(&sourceChange)
	require.NoError(t, err)
	require.Equal(t, source.ChangeID, sourceChange)
}

func assertRestoreKeepsPublication(
	t *testing.T, owner *pgx.Conn, post sqlgen.PublishPostPointersParams,
	restored pgtype.UUID, published sqlgen.PublishPostPointersRow,
) {
	t.Helper()

	var draft, live pgtype.UUID

	var first pgtype.Timestamptz

	err := owner.QueryRow(t.Context(), `SELECT head.draft_revision_id, head.published_revision_id, post.first_published_at
		FROM public.post_translations AS head JOIN public.posts AS post ON post.id = head.post_id
		WHERE post.id = $1 AND head.locale = $2`, post.PostID, post.Locale).Scan(&draft, &live, &first)
	require.NoError(t, err)
	require.Equal(t, restored, draft)
	require.Equal(t, published.PublishedRevisionID, live)
	require.Equal(t, published.FirstPublishedAt, first)
}

func TestRestorePostSharedSQLCopiesRetainedRelations(t *testing.T) {
	t.Parallel()

	fixture, post, _ := postPublishReceiptFixture(t)
	ctx := t.Context()
	owner := fixture.database.connection
	_, err := sqlgen.New(owner).PublishPostPointers(ctx, post)
	require.NoError(t, err)

	transaction, err := owner.Begin(ctx)
	require.NoError(t, err)

	defer rollbackProvisionWriter(t, transaction)

	queries := sqlgen.New(transaction)
	current := changeSharedPostBeforeRestore(t, transaction, post)
	generated := draftSQLParams(ctx, t, transaction, post.PostID.String(), post.ExpectedLocaleRevisionID.String())
	params := sqlgen.RestorePostSharedDraftParams{
		PostID: post.PostID, ExpectedRevisionID: current.ID,
		SourceRevisionID: post.ExpectedLocaleRevisionID, RevisionID: generated.RevisionID,
		ChangeID: generated.ChangeID, ActorID: generated.ActorID, CommandID: generated.CommandID,
	}
	_, err = queries.RestorePostSharedDraft(ctx, params)
	require.ErrorIs(t, err, pgx.ErrNoRows)

	params.SourceRevisionID = post.ExpectedSharedRevisionID
	restored, err := queries.RestorePostSharedDraft(ctx, params)
	require.NoError(t, err)
	require.Equal(t, params.RevisionID, restored.ID)
	require.EqualValues(t, 3, restored.Sequence)
	require.NoError(t, transaction.Commit(ctx))

	assertRestoredPostShared(t, owner, post, restored.ID)
}

func changeSharedPostBeforeRestore(
	t *testing.T, transaction pgx.Tx, post sqlgen.PublishPostPointersParams,
) sqlgen.AppendPostSharedDraftRow {
	t.Helper()

	ctx := t.Context()
	author := insertAuthorSchema(t, transaction, "post-restore-current")
	generated := draftSQLParams(ctx, t, transaction, post.PostID.String(), post.ExpectedLocaleRevisionID.String())
	params := sqlgen.AppendPostSharedDraftParams{
		PostID: post.PostID, ExpectedRevisionID: post.ExpectedSharedRevisionID, RevisionID: generated.RevisionID,
		ChangeID: generated.ChangeID, ActorID: generated.ActorID, CommandID: generated.CommandID,
		AuthorIds: make([]pgtype.UUID, 1), TagIds: []pgtype.UUID{},
		AttachmentID: pgtype.UUID{Bytes: [16]byte{}, Valid: false},
	}
	require.NoError(t, params.AuthorIds[0].Scan(author))
	current, err := sqlgen.New(transaction).AppendPostSharedDraft(ctx, params)
	require.NoError(t, err)

	return current
}

func assertRestoredPostShared(
	t *testing.T, owner *pgx.Conn, post sqlgen.PublishPostPointersParams, restored pgtype.UUID,
) {
	t.Helper()

	ctx := t.Context()
	queries := sqlgen.New(owner)
	key := sqlgen.ReadPostSharedHistorySnapshotParams{PostID: post.PostID, RevisionID: post.ExpectedSharedRevisionID}
	source, err := queries.ReadPostSharedHistorySnapshot(ctx, key)
	require.NoError(t, err)

	key.RevisionID = restored
	actual, err := queries.ReadPostSharedHistorySnapshot(ctx, key)
	require.NoError(t, err)
	require.Equal(t, source.AuthorIds, actual.AuthorIds)
	require.Equal(t, source.TagIds, actual.TagIds)
	require.Equal(t, source.AttachmentID, actual.AttachmentID)

	var valid bool

	err = owner.QueryRow(ctx, `SELECT post.draft_global_revision_id = $2 AND post.published_global_revision_id = $3
		AND change.save_kind = 3 AND change.source_change_id = source.change_id
		FROM public.posts AS post
		JOIN public.post_global_revisions AS target ON target.id = $2
		JOIN public.post_global_revisions AS source ON source.id = $3
		JOIN public.post_changes AS change ON change.id = target.change_id
		WHERE post.id = $1`, post.PostID, restored, source.RevisionID).Scan(&valid)
	require.NoError(t, err)
	require.True(t, valid)
}
