//go:build integration

package postgres_test

import (
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
)

func TestCreatePostInitialSQL(t *testing.T) {
	t.Parallel()

	fixture := newPostRevisionFixture(t)
	authorID := insertAuthorSchema(t, fixture.transaction, "post-author")

	params := initialPostParams(t, fixture.transaction, authorID)
	secondAuthorID := insertAuthorSchema(t, fixture.transaction, "second-post-author")

	var secondAuthor, absent pgtype.UUID

	require.NoError(t, secondAuthor.Scan(secondAuthorID))

	params.AuthorIds = append(params.AuthorIds, secondAuthor)
	params.TargetPostIds = []pgtype.UUID{params.PostID, params.PostID}
	params.ExternalLinkIds = []pgtype.UUID{absent, absent}

	created, err := sqlgen.New(fixture.transaction).CreatePostInitial(t.Context(), params)
	require.NoError(t, err)
	require.Equal(t, params.PostID, created)
	require.NoError(t, fixture.transaction.Commit(t.Context()))

	var valid bool

	err = fixture.database.connection.QueryRow(t.Context(), `SELECT EXISTS (
		SELECT 1 FROM public.posts AS post
		JOIN public.post_global_revisions AS shared ON shared.id = post.draft_global_revision_id
		JOIN public.post_global_revision_authors AS author ON author.revision_id = shared.id
		JOIN public.post_translations AS head ON head.post_id = post.id
		JOIN public.post_translation_revisions AS snapshot ON snapshot.id = head.draft_revision_id
		JOIN public.post_slugs AS slug ON slug.post_id = post.id AND slug.locale = head.locale
		WHERE post.id = $1 AND author.author_id = $2 AND author.position = 0
			AND shared.sequence = 1 AND snapshot.sequence = 1 AND shared.change_id = snapshot.change_id
			AND EXISTS (SELECT 1 FROM public.post_global_revision_authors AS member
				WHERE member.revision_id = shared.id AND member.author_id = $4 AND member.position = 1)
			AND slug.normalized_slug = $3 AND slug.is_draft AND NOT slug.is_published
	)`, params.PostID, params.AuthorIds[0], params.Slug, secondAuthor).Scan(&valid)
	require.NoError(t, err)
	require.True(t, valid)

	links, err := sqlgen.New(fixture.database.connection).ListPostRevisionLinks(t.Context(), params.RevisionID)
	require.NoError(t, err)
	require.Len(t, links, 2)
	require.Equal(t, params.PostID, links[0].TargetPostID)
	require.Equal(t, params.PostID, links[1].TargetPostID)
}

func TestCreatePostInitialSQLRollsBackSlugCollision(t *testing.T) {
	t.Parallel()

	fixture := newPostRevisionFixture(t)
	reserved, _ := insertPostRevision(t, fixture.transaction)
	authorID := insertAuthorSchema(t, fixture.transaction, "collision-author")
	require.NoError(t, fixture.transaction.Commit(t.Context()))

	transaction, err := fixture.database.connection.Begin(t.Context())
	require.NoError(t, err)
	t.Cleanup(func() { rollbackProvisionWriter(t, transaction) })

	params := initialPostParams(t, transaction, authorID)
	params.Slug = reserved

	_, err = sqlgen.New(transaction).CreatePostInitial(t.Context(), params)
	require.NoError(t, err)
	requireJobSQLState(t, transaction.Commit(t.Context()), "23505")

	var found bool

	err = fixture.database.connection.QueryRow(t.Context(), `SELECT EXISTS (
		SELECT 1 FROM public.posts WHERE id = $1
		UNION ALL SELECT 1 FROM public.post_changes WHERE id = $2
		UNION ALL SELECT 1 FROM public.post_global_revisions WHERE id = $3
		UNION ALL SELECT 1 FROM public.post_translation_revisions WHERE id = $4
	)`, params.PostID, params.ChangeID, params.GlobalRevisionID, params.RevisionID).Scan(&found)
	require.NoError(t, err)
	require.False(t, found)
}

func initialPostParams(t *testing.T, transaction pgx.Tx, authorID string) sqlgen.CreatePostInitialParams {
	t.Helper()

	var (
		params sqlgen.CreatePostInitialParams
		author pgtype.UUID
	)

	require.NoError(t, author.Scan(authorID))
	err := transaction.QueryRow(t.Context(), `SELECT uuidv7() AS post_id, uuidv7() AS change_id,
		uuidv7() AS shared_id, uuidv7() AS local_id, gen_random_uuid(), $1::uuid`, acceptanceActorID).
		Scan(&params.PostID, &params.ChangeID, &params.GlobalRevisionID, &params.RevisionID,
			&params.CommandID, &params.ActorID)
	require.NoError(t, err)

	params.Locale, params.Slug = schemaAuthorEnglish, "new-post"
	params.Title, params.Content = "Heading", "Initial text"
	params.AuthorIds, params.TagIds = []pgtype.UUID{author}, []pgtype.UUID{}
	params.TargetPostIds, params.ExternalLinkIds = []pgtype.UUID{}, []pgtype.UUID{}

	return params
}
