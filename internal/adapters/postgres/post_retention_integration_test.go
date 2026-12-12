//go:build integration

package postgres_test

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/markdown"
	"github.com/RevoTale/cms-go/internal/adapters/postgres"
	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

const prunePostAutosavesSQL = "SELECT public.prune_post_autosaves($1::uuid, $2::text, $3::integer)"

func TestPostRetentionPreservesLocaleHistoryAndReceipts(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()

	fixture, draft, _ := postPublishReceiptFixture(t)
	owner := fixture.database.connection
	other := seedPostSearchSecondLocale(ctx, t, owner, draft)
	media := insertEditorAttachment(t, fixture)
	saved, command, service, scope, publish := firstRetentionAutosave(ctx, t, fixture, draft)
	seedRetentionLocaleHistory(ctx, t, fixture, draft, saved, scope, publish, media)
	_, err := fixture.connection.Exec(ctx, prunePostAutosavesSQL, draft.PostID, draft.Locale, 100)
	requireJobSQLState(t, err, "42501")

	var removed int

	require.NoError(t, owner.QueryRow(ctx, prunePostAutosavesSQL, draft.PostID, draft.Locale, 1).Scan(&removed))
	require.Equal(t, 1, removed)
	require.NoError(t, owner.QueryRow(ctx, prunePostAutosavesSQL, draft.PostID, draft.Locale, 100).Scan(&removed))
	require.Equal(t, 2, removed)
	require.NoError(t, owner.QueryRow(ctx, prunePostAutosavesSQL, draft.PostID, draft.Locale, 100).Scan(&removed))
	require.Zero(t, removed)
	assertRetentionLocaleSnapshots(ctx, t, owner, draft, other)

	replayed, err := service.Apply(ctx, scope, command)
	require.NoError(t, err)
	require.Equal(t, saved, replayed)
}

func TestPostRetentionKeepsSharedHeadAndNewestRevisions(t *testing.T) {
	t.Parallel()

	fixture, draft, _ := postPublishReceiptFixture(t)
	ctx := t.Context()
	owner := fixture.database.connection
	require.NoError(t, pgx.BeginFunc(ctx, owner, func(tx pgx.Tx) error {
		for sequence := int64(2); sequence <= 54; sequence++ {
			_, err := tx.Exec(ctx, `WITH change AS (
				INSERT INTO public.post_changes (id, post_id, actor_id, command_id, origin, save_kind)
				VALUES (uuidv7(), $1, $2, gen_random_uuid(), 1, 1) RETURNING id
			), revision AS (
				INSERT INTO public.post_global_revisions (id, post_id, change_id, sequence, author_count, tag_count)
				SELECT uuidv7(), $1, change.id, $3, 0, 0 FROM change RETURNING id
			)
			UPDATE public.posts SET draft_global_revision_id = revision.id, draft_global_sequence = $3
				FROM revision WHERE posts.id = $1`, draft.PostID, acceptanceActorID, sequence)
			require.NoError(t, err)
		}

		return nil
	}))

	require.Len(t, retentionJobIDs(ctx, t, owner, draft.PostID, "shared", 1), 1)

	var removed, kept int

	require.NoError(t, owner.QueryRow(ctx, prunePostAutosavesSQL, draft.PostID, nil, 100).Scan(&removed))
	require.Equal(t, 3, removed)
	require.NoError(t, owner.QueryRow(ctx, `SELECT count(*) FROM public.post_global_revisions WHERE post_id = $1
		AND (sequence >= 5 OR sequence = 1)`, draft.PostID).Scan(&kept))
	require.Equal(t, 51, kept)
	require.NoError(t, owner.QueryRow(ctx, `SELECT count(*) FROM public.post_translations
		WHERE post_id = $1 AND draft_revision_id = $2`, draft.PostID, draft.ExpectedLocaleRevisionID).Scan(&kept))
	require.Equal(t, 1, kept)

	_, err := owner.Exec(ctx, prunePostAutosavesSQL, draft.PostID, nil, 0)
	requireJobSQLState(t, err, "22023")
}

func firstRetentionAutosave(
	ctx context.Context, t *testing.T, fixture apiRoleFixture, draft sqlgen.PublishPostPointersParams,
) (application.PostDraftReceipt, content.PostDraftCommand, *application.PostDraftService,
	*application.AuthScope, *application.PostPublishService,
) {
	t.Helper()

	_, scope := newPostCreationServiceFixture(ctx, t, fixture)
	pool, err := postgres.Open(ctx, fixture.address, 4)
	require.NoError(t, err)
	t.Cleanup(pool.Close)

	service, err := application.NewPostDraftService(postgres.NewPostDraftStore(pool), markdown.References)
	require.NoError(t, err)
	publish, err := application.NewPostPublishService(postgres.NewPostPublishStore(pool))
	require.NoError(t, err)

	input := restrictedDraftCommand(t, draft.PostID.String(), draft.ExpectedLocaleRevisionID.String()).Input()
	input.SaveKind = content.PostDraftAutosave
	command, err := content.NewPostDraftCommand(sharedFixtureCommandID(t), input)
	require.NoError(t, err)

	saved, err := service.Apply(ctx, scope, command)
	require.NoError(t, err)

	return saved, command, service, scope, publish
}

func seedRetentionLocaleHistory(
	ctx context.Context, t *testing.T, fixture apiRoleFixture, draft sqlgen.PublishPostPointersParams,
	saved application.PostDraftReceipt, scope *application.AuthScope, publish *application.PostPublishService,
	media pgtype.UUID,
) {
	t.Helper()

	owner := fixture.database.connection
	head := appendRetentionAutosaves(ctx, t, owner, draft.PostID, sqlPublishFixtureID(saved.Head.RevisionID), 1, media)
	restorer, _ := newPostRestoreServiceFixture(ctx, t, fixture)
	source := restoreStoreFixtureID(t, head)
	restore := postRestoreFixtureCommand(t, content.PostRestoreTarget{
		PostID: saved.PostID, Locale: locale.English, SourceRevisionID: source, ExpectedRevisionID: source,
	})
	restored, err := restorer.Apply(ctx, scope, restore)
	require.NoError(t, err)

	head = appendRetentionAutosaves(ctx, t, owner, draft.PostID, sqlPublishFixtureID(restored.Head.RevisionID), 1,
		pgtype.UUID{Bytes: [16]byte{}, Valid: false})
	target := content.PostPublishTarget{
		PostID: saved.PostID, Locale: locale.English, Mode: content.PublishLocaleAndShared,
		SharedRevisionID: restoreStoreFixtureID(t, draft.ExpectedSharedRevisionID),
		LocaleRevisionID: restoreStoreFixtureID(t, head),
	}
	applyNewPublishStoreCommand(ctx, t, publish, scope, target)

	head = appendRetentionAutosaves(ctx, t, owner, draft.PostID, head, 52, pgtype.UUID{Bytes: [16]byte{}, Valid: false})
	target.LocaleRevisionID, target.Mode = restoreStoreFixtureID(t, head), content.PublishLocaleOnly
	applyNewPublishStoreCommand(ctx, t, publish, scope, target)
}

func appendRetentionAutosaves(
	ctx context.Context, t *testing.T, owner *pgx.Conn, post, previous pgtype.UUID, count int, media pgtype.UUID,
) pgtype.UUID {
	t.Helper()

	require.NoError(t, pgx.BeginFunc(ctx, owner, func(tx pgx.Tx) error {
		queries := sqlgen.New(tx)

		for range count {
			input := draftSQLParams(ctx, t, tx, post.String(), previous.String())
			input.SaveKind, input.SeoMediaID = 1, media
			input.TargetPostIds = []pgtype.UUID{post}
			input.ExternalLinkIds = []pgtype.UUID{{Bytes: [16]byte{}, Valid: false}}
			row, err := queries.AppendPostTranslationDraft(ctx, input)
			require.NoError(t, err)

			previous = row.ID
		}

		return nil
	}))

	return previous
}

func assertRetentionLocaleSnapshots(
	ctx context.Context, t *testing.T, owner *pgx.Conn, draft, other sqlgen.PublishPostPointersParams,
) {
	t.Helper()

	var retained []int64

	err := owner.QueryRow(ctx, `SELECT array_agg(sequence ORDER BY sequence)
		FROM public.post_translation_revisions WHERE post_id = $1 AND locale = $2 AND sequence < 8`,
		draft.PostID, draft.Locale).Scan(&retained)
	require.NoError(t, err)
	require.Equal(t, []int64{1, 3, 4, 5}, retained)

	var count int

	err = owner.QueryRow(ctx, `SELECT count(*) FROM public.post_translation_revisions
		WHERE post_id = $1 AND locale = $2 AND seo_media_id IS NOT NULL`, draft.PostID, draft.Locale).Scan(&count)
	require.NoError(t, err)
	require.Equal(t, 2, count)
	err = owner.QueryRow(ctx, `SELECT count(*) FROM public.post_translation_revisions WHERE id = $1`,
		other.ExpectedLocaleRevisionID).Scan(&count)
	require.NoError(t, err)
	require.Equal(t, 1, count)
}

func TestPostRetentionLocksTheEditorialPost(t *testing.T) {
	t.Parallel()

	fixture, draft, _ := postPublishReceiptFixture(t)
	ctx := t.Context()
	owner := fixture.database.connection
	writer, err := owner.Begin(ctx)
	require.NoError(t, err)

	defer rollbackProvisionWriter(t, writer)

	_, err = writer.Exec(ctx, "SELECT id FROM public.posts WHERE id = $1 FOR UPDATE", draft.PostID)
	require.NoError(t, err)

	pruner, err := pgx.Connect(ctx, fixture.database.address)
	require.NoError(t, err)
	t.Cleanup(func() {
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Second)
		defer cancel()

		require.NoError(t, pruner.Close(cleanup))
	})

	_, err = pruner.Exec(ctx, "SET lock_timeout = '100ms'")
	require.NoError(t, err)
	_, err = pruner.Exec(ctx, prunePostAutosavesSQL, draft.PostID, draft.Locale, 10)
	requireJobSQLState(t, err, "55P03")
	require.NoError(t, writer.Commit(ctx))

	removed, err := sqlgen.New(pruner).PrunePostAutosaves(ctx, sqlgen.PrunePostAutosavesParams{
		PostID: draft.PostID, Locale: pgtype.Text{String: draft.Locale, Valid: true}, BatchLimit: 10,
	})
	require.NoError(t, err)
	require.Zero(t, removed)
}

func TestPostRetentionMigrationKeepsPopulatedDatabase(t *testing.T) {
	t.Parallel()

	fixture := newAcceptanceDatabaseFixtureAt(t, acceptanceBeforePostSearch)
	applyAcceptanceMigrations(t, fixture.address, acceptanceNextMigration)
	applyAcceptanceMigrations(t, fixture.address, acceptanceNextMigration)
	requireAuthorFixtureSchema(t, fixture.connection, "20261113001500")
	postID := seedPostBeforePublishSchema(t, fixture.connection)
	seedBeforeRestorePublication(t, fixture.connection, postID)
	before := readBeforeRestoreAudit(t, fixture.connection, postID)

	applyAcceptanceMigrations(t, fixture.address, acceptanceNextMigration)
	requireAuthorFixtureSchema(t, fixture.connection, "20261113001600")
	require.JSONEq(t, before, readBeforeRestoreAudit(t, fixture.connection, postID))

	var removed int

	err := fixture.connection.QueryRow(t.Context(), prunePostAutosavesSQL, postID, "en-US", 100).Scan(&removed)
	require.NoError(t, err)
	require.Zero(t, removed)
}
