//go:build integration

package postgres_test

import (
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"
)

func TestRevisionsGlobalScope(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name  string
		sql   string
		state string
	}{
		{name: "valid", sql: `UPDATE public.posts
			SET draft_global_revision_id = $2, draft_global_sequence = 1 WHERE id = $1`, state: ""},
		{name: "foreign draft", sql: `UPDATE public.posts
			SET draft_global_revision_id = $2, draft_global_sequence = 1 WHERE id <> $1`, state: "23503"},
		{name: "foreign published", sql: `UPDATE public.posts
			SET published_global_revision_id = $2 WHERE id <> $1`, state: "23503"},
		{name: "sequence jump", sql: `UPDATE public.posts
			SET draft_global_revision_id = $2, draft_global_sequence = 2 WHERE id = $1`, state: "23514"},
		{name: "immutable", sql: `UPDATE public.post_global_revisions
			SET sequence = 2 WHERE post_id = $1 AND id = $2`, state: "23514"},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			fixture := newPostRevisionFixture(t)
			postID, _ := insertPostRevision(t, fixture.transaction)
			insertPostRevision(t, fixture.transaction)
			revisionID := insertPostGlobalRevision(t, fixture.transaction, postID, 0)

			_, err := fixture.transaction.Exec(t.Context(), test.sql, postID, revisionID)
			if err == nil {
				_, err = fixture.transaction.Exec(t.Context(), authorSchemaImmediate)
			}

			if test.state == "" {
				require.NoError(t, err)
				require.NoError(t, fixture.transaction.Commit(t.Context()))

				return
			}

			requireJobSQLState(t, err, test.state)
		})
	}
}

func TestRevisionsGlobalAuthorOrder(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name     string
		position int
		delete   string
		state    string
	}{
		{name: "contiguous positions", position: 1, delete: "", state: ""},
		{name: "duplicate position", position: 0, delete: "", state: "23505"},
		{name: "missing position", position: -1, delete: "", state: "23514"},
		{
			name: "retained relation", position: 1, state: "23514",
			delete: "DELETE FROM public.post_global_revision_authors WHERE revision_id = $1",
		},
		{
			name: "discarded snapshot", position: 1, state: "",
			delete: "DELETE FROM public.post_global_revisions WHERE id = $1",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			fixture := newPostRevisionFixture(t)
			postID, _ := insertPostRevision(t, fixture.transaction)
			revisionID := insertPostGlobalRevision(t, fixture.transaction, postID, 2)
			first := insertAuthorSchema(t, fixture.transaction, "first")
			second := insertAuthorSchema(t, fixture.transaction, "second")

			const insert = `INSERT INTO public.post_global_revision_authors
				(revision_id, author_id, position, relation_count) VALUES ($1, $2, $3, 2)`

			_, err := fixture.transaction.Exec(t.Context(), insert, revisionID, first, 0)
			require.NoError(t, err)

			if test.position >= 0 {
				_, err = fixture.transaction.Exec(t.Context(), insert, revisionID, second, test.position)
			}

			if err == nil && test.delete != "" {
				_, err = fixture.transaction.Exec(t.Context(), test.delete, revisionID)
			}

			if err == nil {
				err = fixture.transaction.Commit(t.Context())
			}

			if test.state == "" {
				require.NoError(t, err)

				return
			}

			requireJobSQLState(t, err, test.state)
		})
	}
}

func insertPostGlobalRevision(t *testing.T, transaction pgx.Tx, postID string, authors int) string {
	t.Helper()

	var revisionID string

	err := transaction.QueryRow(t.Context(), `INSERT INTO public.post_global_revisions
		(id, post_id, change_id, sequence, author_count, tag_count)
		SELECT uuidv7(), post_id, id, 1, $2, 0 FROM public.post_changes WHERE post_id = $1
		RETURNING id::text`, postID, authors).Scan(&revisionID)
	require.NoError(t, err)

	return revisionID
}
