//go:build integration

package postgres_test

import (
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
)

func TestSavePostSharedDraftSQL(t *testing.T) {
	t.Parallel()

	fixture := newPostRevisionFixture(t)
	author := insertAuthorSchema(t, fixture.transaction, "shared-draft-author")
	initial := initialPostParams(t, fixture.transaction, author)
	queries := sqlgen.New(fixture.transaction)
	_, err := queries.CreatePostInitial(t.Context(), initial)
	require.NoError(t, err)

	params := sharedPostParams(t, fixture.transaction, initial)
	newAuthor := insertAuthorSchema(t, fixture.transaction, "new-shared-author")
	require.NoError(t, params.AuthorIds[0].Scan(newAuthor))
	saved, err := queries.AppendPostSharedDraft(t.Context(), params)
	require.NoError(t, err)
	require.Equal(t, params.RevisionID, saved.ID)
	require.EqualValues(t, 2, saved.Sequence)

	_, err = queries.AppendPostSharedDraft(t.Context(), params)
	require.ErrorIs(t, err, pgx.ErrNoRows)
	require.NoError(t, fixture.transaction.Commit(t.Context()))

	assertSharedPostIsolation(t, fixture.database, initial, params)
}

func assertSharedPostIsolation(
	t *testing.T, database acceptanceDatabaseFixture, initial sqlgen.CreatePostInitialParams,
	params sqlgen.AppendPostSharedDraftParams,
) {
	t.Helper()

	var localized, shared pgtype.UUID

	err := database.connection.QueryRow(t.Context(), `SELECT head.draft_revision_id, post.draft_global_revision_id
		FROM public.posts AS post JOIN public.post_translations AS head ON head.post_id = post.id
		WHERE post.id = $1 AND head.locale = $2`, initial.PostID, initial.Locale).Scan(&localized, &shared)
	require.NoError(t, err)
	require.Equal(t, initial.RevisionID, localized)
	require.Equal(t, params.RevisionID, shared)

	var author pgtype.UUID

	err = database.connection.QueryRow(t.Context(), `SELECT author_id FROM public.post_global_revision_authors
		WHERE revision_id = $1 AND position = 0`, shared).Scan(&author)
	require.NoError(t, err)
	require.Equal(t, params.AuthorIds[0], author)
}

func sharedPostParams(
	t *testing.T, transaction pgx.Tx, initial sqlgen.CreatePostInitialParams,
) sqlgen.AppendPostSharedDraftParams {
	t.Helper()

	var params sqlgen.AppendPostSharedDraftParams

	params.PostID, params.ExpectedRevisionID = initial.PostID, initial.GlobalRevisionID
	params.ActorID, params.AuthorIds, params.TagIds = initial.ActorID, []pgtype.UUID{initial.AuthorIds[0]}, initial.TagIds

	err := transaction.QueryRow(t.Context(), "SELECT uuidv7() AS revision, uuidv7(), gen_random_uuid()").
		Scan(&params.RevisionID, &params.ChangeID, &params.CommandID)
	require.NoError(t, err)

	return params
}
