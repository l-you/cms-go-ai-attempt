//go:build integration

package postgres_test

import (
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRevisionsLocalScope(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name  string
		sql   string
		state string
	}{
		{name: "cross post", sql: `UPDATE public.post_translations
			SET draft_revision_id = $2, draft_sequence = 2 WHERE post_id = $1 AND locale = 'en-US'`, state: "23503"},
		{name: "cross locale", sql: `UPDATE public.post_translations
			SET locale = 'uk-UA' WHERE post_id = $1 AND draft_revision_id <> $2`, state: "23503"},
		{name: "published cross post", sql: `UPDATE public.post_translations
			SET published_revision_id = $2 WHERE post_id = $1`, state: "23503"},
		{name: "sequence jump", sql: `UPDATE public.post_translations
			SET draft_sequence = 3 WHERE post_id = $1 AND draft_revision_id <> $2`, state: "23514"},
		{name: "sequence mismatch", sql: `UPDATE public.post_translations
			SET draft_sequence = 2 WHERE post_id = $1 AND draft_revision_id <> $2`, state: "23503"},
		{name: "immutable", sql: `UPDATE public.post_translation_revisions
			SET title = 'changed' WHERE post_id = $1 AND id <> $2`, state: "23514"},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			fixture := newPostRevisionFixture(t)
			postID, revisionID := insertPostRevision(t, fixture.transaction)
			_, foreignRevision := insertPostRevision(t, fixture.transaction)
			assert.NotEqual(t, revisionID, foreignRevision)

			_, err := fixture.transaction.Exec(t.Context(), test.sql, postID, foreignRevision)
			if err == nil {
				_, err = fixture.transaction.Exec(t.Context(), authorSchemaImmediate)
			}

			requireJobSQLState(t, err, test.state)
		})
	}
}

func TestRevisionsDerivesUnicodeKind(t *testing.T) {
	t.Parallel()

	fixture := newPostRevisionFixture(t)
	_, revisionID := insertPostRevision(t, fixture.transaction)

	var kind int16

	err := fixture.transaction.QueryRow(t.Context(),
		"SELECT post_kind FROM public.post_translation_revisions WHERE id = $1", revisionID).Scan(&kind)
	require.NoError(t, err)
	assert.EqualValues(t, 2, kind)
	require.NoError(t, fixture.transaction.Commit(t.Context()))
}

type postRevisionFixture struct {
	transaction pgx.Tx
	database    acceptanceDatabaseFixture
}

func newPostRevisionFixture(t *testing.T) postRevisionFixture {
	t.Helper()

	database := newAcceptanceDatabaseFixture(t)
	transaction, err := database.connection.Begin(t.Context())
	require.NoError(t, err)
	t.Cleanup(func() { rollbackProvisionWriter(t, transaction) })

	_, err = transaction.Exec(t.Context(), userFixtureSQL)
	require.NoError(t, err)

	return postRevisionFixture{transaction: transaction, database: database}
}

func insertPostRevision(t *testing.T, transaction pgx.Tx) (string, string) {
	t.Helper()

	return insertPostRevisionWithReferences(t, transaction, 0)
}

func insertPostRevisionWithReferences(t *testing.T, transaction pgx.Tx, count int32) (string, string) {
	t.Helper()

	return insertPostRevisionAtLocale(t, transaction, count, schemaAuthorEnglish, "")
}

func insertPostRevisionAtLocale(
	t *testing.T, transaction pgx.Tx, count int32, localeCode, slug string,
) (string, string) {
	t.Helper()

	var postID, revisionID string

	err := transaction.QueryRow(t.Context(), `WITH post AS (
		INSERT INTO public.posts (id) VALUES (uuidv7()) RETURNING id
	), change AS (
		INSERT INTO public.post_changes (id, post_id, actor_id, command_id, origin, save_kind)
		SELECT uuidv7(), id, $1, gen_random_uuid(), 1, 2 FROM post RETURNING id, post_id
	), revision AS (
		INSERT INTO public.post_translation_revisions
			(id, post_id, locale, change_id, sequence, title, content, slug, reference_count)
		SELECT uuidv7(), post_id, $3, id, 1, 'Title', repeat(chr(128578), 255),
			COALESCE(NULLIF($4::text, ''), post_id::text), $2 FROM change
		RETURNING id, post_id
	)
	INSERT INTO public.post_translations (post_id, locale, draft_sequence, draft_revision_id)
	SELECT post_id, $3, 1, id FROM revision RETURNING post_id::text, draft_revision_id::text`,
		acceptanceActorID, count, localeCode, slug).Scan(&postID, &revisionID)
	require.NoError(t, err)

	return postID, revisionID
}
