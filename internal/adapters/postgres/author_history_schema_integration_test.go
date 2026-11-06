//go:build integration

package postgres_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const authorSchemaImmediate = "SET CONSTRAINTS ALL IMMEDIATE"

func TestAuthorHistorySchemaCreatesIndependentLocaleHeads(t *testing.T) {
	t.Parallel()

	database := newAcceptanceDatabaseFixture(t)
	transaction, err := database.connection.Begin(t.Context())
	require.NoError(t, err)
	t.Cleanup(func() { rollbackProvisionWriter(t, transaction) })

	_, err = transaction.Exec(t.Context(), userFixtureSQL)
	require.NoError(t, err)

	// The same CMS user can own more than one public author profile.
	first := insertAuthorSchema(t, transaction, "first-author")
	insertAuthorSchema(t, transaction, "second-author")
	err = transaction.Commit(t.Context())
	require.NoError(t, err)

	var locales, snapshots int

	err = database.connection.QueryRow(t.Context(), `SELECT
        (SELECT count(*) FROM public.author_translations WHERE author_id = $1),
        (SELECT count(*) FROM public.author_translation_revisions WHERE author_id = $1)`,
		first).Scan(&locales, &snapshots)
	require.NoError(t, err)
	assert.Equal(t, 2, locales)
	assert.Equal(t, 2, snapshots)
}

func TestAuthorHistorySchemaRejectsUnpairedEdits(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name string
		sql  string
	}{
		{"shared fields without snapshot", "UPDATE public.authors SET slug = 'rewritten' WHERE id = $1"},
		{"translation without snapshot", "UPDATE public.author_translations SET bio = 'rewritten' WHERE author_id = $1"},
		{"locale origin without snapshot", "UPDATE public.author_translations SET origin = 3 WHERE author_id = $1"},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			transaction, author := authorSchemaFixture(t)
			_, err := transaction.Exec(t.Context(), test.sql, author)
			require.NoError(t, err)

			_, err = transaction.Exec(t.Context(), authorSchemaImmediate)
			requireJobSQLState(t, err, "23514")
		})
	}
}

func TestAuthorHistorySchemaRejectsVersionJumpAndHistoricalMutation(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name string
		sql  string
	}{
		{"version jump", "UPDATE public.authors SET row_version = 3, current_revision_id = uuidv7() WHERE id = $1"},
		{"global overwrite", "UPDATE public.author_revisions SET slug = 'rewritten' WHERE author_id = $1"},
		{"locale delete", "DELETE FROM public.author_translation_revisions WHERE author_id = $1"},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			transaction, author := authorSchemaFixture(t)
			_, err := transaction.Exec(t.Context(), test.sql, author)
			requireJobSQLState(t, err, "23514")
		})
	}
}

func TestAuthorHistorySchemaRetainsHistoricalAvatar(t *testing.T) {
	t.Parallel()

	transaction, author := authorSchemaFixture(t)

	var blobID, mediaID string

	err := transaction.QueryRow(t.Context(), mediaBlobInsert+" RETURNING id::text",
		mediaFixtureDigest(t), 512, mediaPNG, 32, 64).Scan(&blobID)
	require.NoError(t, err)
	err = transaction.QueryRow(t.Context(), mediaRecordInsert+" RETURNING id::text",
		blobID, "author.png", acceptanceActorID).Scan(&mediaID)
	require.NoError(t, err)

	for _, avatar := range []*string{&mediaID, nil} {
		_, err = transaction.Exec(t.Context(), `WITH change AS (
            INSERT INTO public.metadata_changes (id, actor_id, subject_kind, action, origin, command_id)
            VALUES (uuidv7(), $1, 1, 2, 1, gen_random_uuid()) RETURNING id
        ), head AS (
            UPDATE public.authors SET avatar_id = $3, row_version = row_version + 1, current_revision_id = uuidv7()
            WHERE id = $2 RETURNING id, slug, user_id, avatar_id, row_version, current_revision_id
        )
        INSERT INTO public.author_revisions (id, author_id, row_version, change_id, slug, user_id, avatar_id)
        SELECT head.current_revision_id, head.id, head.row_version, change.id, head.slug, head.user_id, head.avatar_id
        FROM head CROSS JOIN change`, acceptanceActorID, author, avatar)
		require.NoError(t, err)
	}

	_, err = transaction.Exec(t.Context(), authorSchemaImmediate)
	require.NoError(t, err)
	_, err = transaction.Exec(t.Context(), "SAVEPOINT before_avatar_deletion")
	require.NoError(t, err)
	_, err = transaction.Exec(t.Context(), `UPDATE public.media
        SET deleted_at = statement_timestamp(), updated_at = statement_timestamp() WHERE id = $1`, mediaID)
	requireJobSQLState(t, err, "23001")
	_, err = transaction.Exec(t.Context(), "ROLLBACK TO SAVEPOINT before_avatar_deletion")
	require.NoError(t, err)
	_, err = transaction.Exec(t.Context(), "DELETE FROM public.media WHERE id = $1", mediaID)
	requireJobSQLState(t, err, "23001")
}
