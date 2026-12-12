//go:build integration

package postgres_test

import (
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
)

func TestRevisionsMarkdownRejectsIncompleteSnapshot(t *testing.T) {
	t.Parallel()

	fixture := newPostRevisionFixture(t)
	insertPostRevisionWithReferences(t, fixture.transaction, 1)

	requireJobSQLState(t, fixture.transaction.Commit(t.Context()), "23514")
}

func TestRevisionsMarkdownSQLCRoundTrip(t *testing.T) {
	t.Parallel()

	fixture := newPostRevisionFixture(t)
	postID, revisionID := insertPostRevisionWithReferences(t, fixture.transaction, 3)
	link, err := insertExternalLinkSchema(t.Context(), fixture.transaction, "https://example.com/round-trip")
	require.NoError(t, err)

	var post, revision, absent pgtype.UUID

	require.NoError(t, post.Scan(postID))
	require.NoError(t, revision.Scan(revisionID))

	queries := sqlgen.New(fixture.transaction)

	expected := []sqlgen.ListPostRevisionLinksRow{
		{Position: 0, TargetPostID: post, ExternalLinkID: absent},
		{Position: 1, TargetPostID: absent, ExternalLinkID: link.linkID},
		{Position: 2, TargetPostID: post, ExternalLinkID: absent},
	}
	for _, row := range expected {
		require.NoError(t, queries.InsertPostRevisionLink(t.Context(), sqlgen.InsertPostRevisionLinkParams{
			RevisionID: revision, Position: row.Position, ReferenceCount: 3,
			TargetPostID: row.TargetPostID, ExternalLinkID: row.ExternalLinkID,
		}))
	}

	actual, err := queries.ListPostRevisionLinks(t.Context(), revision)
	require.NoError(t, err)
	require.Equal(t, expected, actual)
	require.NoError(t, fixture.transaction.Commit(t.Context()))
}

func TestRevisionsMarkdownOccurrences(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name   string
		second string
		state  string
	}{
		{name: "repeated destination", second: "($1, 1, 2, $2, NULL)", state: ""},
		{name: "interleaved kinds", second: "($1, 1, 2, NULL, $3)", state: ""},
		{name: "occupied position", second: "($1, 0, 2, NULL, $3)", state: "23505"},
		{name: "two targets", second: "($1, 1, 2, $2, $3)", state: "23514"},
		{name: "absent target", second: "($1, 1, 2, uuidv7(), NULL)", state: "23503"},
		{name: "gap", second: "($1, 2, 2, $2, NULL)", state: "23514"},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			fixture := newPostRevisionFixture(t)
			postID, revisionID := insertPostRevisionWithReferences(t, fixture.transaction, 2)
			link, err := insertExternalLinkSchema(t.Context(), fixture.transaction, "https://example.com/post")
			require.NoError(t, err)

			const insert = `INSERT INTO public.translation_revision_links
				(revision_id, position, reference_count, target_post_id, external_link_id)
				VALUES ($1, 0, 2, $2, NULLIF($3::uuid, $3::uuid)), `

			_, err = fixture.transaction.Exec(t.Context(), insert+test.second, revisionID, postID, link.linkID)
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
