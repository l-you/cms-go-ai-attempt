//go:build integration

package postgres_test

import (
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
)

func TestSavePostDraftSlugReservation(t *testing.T) {
	t.Parallel()

	fixture := newPostRevisionFixture(t)
	postID, revisionID := insertPostRevision(t, fixture.transaction)

	var slug string

	err := fixture.transaction.QueryRow(t.Context(),
		"SELECT slug FROM public.post_translation_revisions WHERE id = $1", revisionID).Scan(&slug)
	require.NoError(t, err)

	otherPostID, _ := insertPostRevisionAtLocale(t, fixture.transaction, 0, "uk-UA", slug)
	require.NotEqual(t, postID, otherPostID)

	_, err = fixture.transaction.Exec(t.Context(), authorSchemaImmediate)
	require.NoError(t, err)

	var owner string

	err = fixture.transaction.QueryRow(t.Context(), `SELECT post_id::text FROM public.post_slugs
		WHERE locale = $1 AND normalized_slug = $2 AND is_draft`, schemaAuthorEnglish, slug).Scan(&owner)
	require.NoError(t, err)
	require.Equal(t, postID, owner)

	var reservations int

	err = fixture.transaction.QueryRow(t.Context(),
		"SELECT count(*) FROM public.post_slugs WHERE normalized_slug = $1 AND is_draft", slug).Scan(&reservations)
	require.NoError(t, err)
	require.Equal(t, 2, reservations)
	require.NoError(t, fixture.transaction.Commit(t.Context()))
}

func TestSavePostDraftSlugReleasesPreviousReservation(t *testing.T) {
	t.Parallel()

	fixture := newPostRevisionFixture(t)
	postID, revisionID := insertPostRevision(t, fixture.transaction)
	_, err := fixture.transaction.Exec(t.Context(), authorSchemaImmediate)
	require.NoError(t, err)

	_, err = fixture.transaction.Exec(t.Context(), "SET CONSTRAINTS ALL DEFERRED")
	require.NoError(t, err)

	params := draftSQLParams(t.Context(), t, fixture.transaction, postID, revisionID)
	params.TargetPostIds, params.ExternalLinkIds = []pgtype.UUID{}, []pgtype.UUID{}
	_, err = sqlgen.New(fixture.transaction).AppendPostTranslationDraft(t.Context(), params)
	require.NoError(t, err)
	require.NoError(t, fixture.transaction.Commit(t.Context()))

	var reserved string

	err = fixture.database.connection.QueryRow(t.Context(), `SELECT normalized_slug FROM public.post_slugs
		WHERE post_id = $1 AND locale = $2 AND is_draft`, postID, params.Locale).Scan(&reserved)
	require.NoError(t, err)
	require.Equal(t, params.Slug, reserved)

	var previous bool

	err = fixture.database.connection.QueryRow(t.Context(), `SELECT EXISTS (
		SELECT 1 FROM public.post_slugs WHERE normalized_slug = $1 AND locale = $2
	)`, postID, params.Locale).Scan(&previous)
	require.NoError(t, err)
	require.False(t, previous)
}

func TestSavePostDraftSlugCollisionRollsBack(t *testing.T) {
	t.Parallel()

	fixture := newPostRevisionFixture(t)
	ownerID, _ := insertPostRevision(t, fixture.transaction)
	postID, revisionID := insertPostRevision(t, fixture.transaction)
	require.NoError(t, fixture.transaction.Commit(t.Context()))

	transaction, err := fixture.database.connection.Begin(t.Context())
	require.NoError(t, err)
	t.Cleanup(func() { rollbackProvisionWriter(t, transaction) })

	params := draftSQLParams(t.Context(), t, transaction, postID, revisionID)
	params.Slug = ownerID
	params.TargetPostIds, params.ExternalLinkIds = []pgtype.UUID{}, []pgtype.UUID{}

	_, err = sqlgen.New(transaction).AppendPostTranslationDraft(t.Context(), params)
	require.NoError(t, err)
	requireJobSQLState(t, transaction.Commit(t.Context()), "23505")

	var unchanged string

	err = fixture.database.connection.QueryRow(t.Context(), `SELECT draft_revision_id::text
		FROM public.post_translations WHERE post_id = $1 AND locale = $2`, postID, params.Locale).Scan(&unchanged)
	require.NoError(t, err)
	require.Equal(t, revisionID, unchanged)
}
