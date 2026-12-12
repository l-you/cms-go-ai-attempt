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
	"github.com/RevoTale/cms-go/internal/core/locale"
)

func TestReadPostEditorRestricted(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()

	fixture := authorCreationStoreFixture(t)
	service, scope := newPostCreationServiceFixture(ctx, t, fixture)
	created, err := service.Create(ctx, scope, restrictedPostCreation(t, fixture))
	require.NoError(t, err)

	pool, err := postgres.Open(ctx, fixture.address, 4)
	require.NoError(t, err)
	t.Cleanup(pool.Close)

	require.NoError(t, postgres.NewAPIReadiness(pool).Ready(ctx))
	reader := sqlgen.New(pool)
	key := sqlgen.ReadPostEditorDraftParams{
		PostID: pgtype.UUID{Bytes: created.PostID.Bytes(), Valid: true},
		Locale: string(locale.English),
	}
	draft, err := reader.ReadPostEditorDraft(ctx, key)
	require.NoError(t, err)
	require.Equal(t, created.GlobalRevisionID.String(), draft.DraftGlobalRevisionID.String())
	require.Equal(t, created.RevisionID.String(), draft.DraftRevisionID.String())
	require.False(t, draft.PublishedGlobalRevisionID.Valid)
	require.False(t, draft.PublishedRevisionID.Valid)
	require.Equal(t, "Heading", draft.Title)
	require.Equal(t, "Initial draft", draft.Content)
	require.Equal(t, "restricted-post", draft.Slug)
	require.EqualValues(t, 1, draft.DraftSequence)
	require.EqualValues(t, 1, draft.DraftGlobalSequence)
	assertSharedEditorOrder(t, fixture, key, draft)

	assertPostEditorScopeUnavailable(t, fixture, reader, key)
}

func assertPostEditorScopeUnavailable(
	t *testing.T, fixture apiRoleFixture, reader *sqlgen.Queries, key sqlgen.ReadPostEditorDraftParams,
) {
	t.Helper()

	ctx := t.Context()
	missing := key
	missing.Locale = string(locale.Ukrainian)
	_, err := reader.ReadPostEditorDraft(ctx, missing)
	require.ErrorIs(t, err, pgx.ErrNoRows)

	_, err = fixture.database.connection.Exec(ctx,
		"UPDATE public.posts SET deleted_at = updated_at WHERE id = $1", key.PostID)
	require.NoError(t, err)

	_, err = reader.ReadPostEditorDraft(ctx, key)
	require.ErrorIs(t, err, pgx.ErrNoRows)

	_, err = fixture.connection.Exec(ctx,
		"UPDATE public.post_translations SET locale = locale WHERE false")
	requireJobSQLState(t, err, "42501")
}

func assertSharedEditorOrder(
	t *testing.T, fixture apiRoleFixture, key sqlgen.ReadPostEditorDraftParams, original sqlgen.ReadPostEditorDraftRow,
) {
	t.Helper()

	ctx := t.Context()
	first, err := insertTagSchemaFixture(t, fixture.database, "editor_first", "First", key.Locale)
	require.NoError(t, err)
	second, err := insertTagSchemaFixture(t, fixture.database, "editor_second", "Second", key.Locale)
	require.NoError(t, err)
	attachment := insertEditorAttachment(t, fixture)

	transaction, err := fixture.database.connection.Begin(ctx)
	require.NoError(t, err)

	defer rollbackProvisionWriter(t, transaction)

	var revision pgtype.UUID

	err = transaction.QueryRow(ctx, `WITH change AS (
		INSERT INTO public.post_changes (id, post_id, actor_id, command_id, origin, save_kind)
		VALUES (uuidv7(), $1, $2, gen_random_uuid(), 1, 2) RETURNING id
	) INSERT INTO public.post_global_revisions (id, post_id, change_id, sequence, attachment_id, author_count, tag_count)
	SELECT uuidv7(), $1, id, 2, $3, 1, 2 FROM change RETURNING id`,
		key.PostID, acceptanceActorID, attachment).Scan(&revision)
	require.NoError(t, err)
	_, err = transaction.Exec(ctx, `INSERT INTO public.post_global_revision_authors
		(revision_id, author_id, position, relation_count) VALUES ($1, $2, 0, 1)`, revision, original.AuthorIds[0])
	require.NoError(t, err)
	_, err = transaction.Exec(ctx, `INSERT INTO public.post_global_revision_tags
		(revision_id, tag_id, position, relation_count) VALUES ($1, $2, 1, 2), ($1, $3, 0, 2)`,
		revision, first.tagID, second.tagID)
	require.NoError(t, err)
	_, err = transaction.Exec(ctx, `UPDATE public.posts SET draft_global_revision_id = $1,
		draft_global_sequence = 2 WHERE id = $2`, revision, key.PostID)
	require.NoError(t, err)
	require.NoError(t, transaction.Commit(ctx))

	draft, err := sqlgen.New(fixture.connection).ReadPostEditorDraft(ctx, key)
	require.NoError(t, err)
	require.Equal(t, revision, draft.DraftGlobalRevisionID)
	require.Equal(t, original.DraftRevisionID, draft.DraftRevisionID)
	require.Equal(t, []pgtype.UUID{second.tagID, first.tagID}, draft.TagIds)
	require.Equal(t, original.AuthorIds, draft.AuthorIds)
	require.Equal(t, attachment, draft.AttachmentID)
}

func insertEditorAttachment(t *testing.T, fixture apiRoleFixture) pgtype.UUID {
	t.Helper()

	var blob, attachment pgtype.UUID

	err := fixture.database.connection.QueryRow(t.Context(), mediaBlobInsert+" RETURNING id",
		mediaFixtureDigest(t), 512, mediaPNG, 32, 64).Scan(&blob)
	require.NoError(t, err)
	err = fixture.database.connection.QueryRow(t.Context(), mediaRecordInsert+" RETURNING id",
		blob, "editor-attachment.png", acceptanceActorID).Scan(&attachment)
	require.NoError(t, err)

	return attachment
}
