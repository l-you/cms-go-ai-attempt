//go:build integration

package postgres_test

import (
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

func TestPostSearchProjectionSchemaBindsExactRevisionOwnership(t *testing.T) {
	t.Parallel()

	fixture, input, _ := postPublishReceiptFixture(t)
	ctx, conn := t.Context(), fixture.database.connection
	_, err := sqlgen.New(conn).PublishPostPointers(ctx, input)
	require.NoError(t, err)

	_, err = conn.Exec(ctx, `INSERT INTO public.search_documents (
		subject_kind, subject_id, post_id, locale, post_global_revision_id, post_locale_revision_id,
		display_title, body_text, seo_text, search_config, subject_priority, source_updated_at
	) SELECT 1, $1, $1, locale.code, $3, $4, 'comet', 'planet', 'galaxy', locale.search_config,
		10, post.updated_at FROM public.posts AS post CROSS JOIN public.locales AS locale
		WHERE post.id = $1 AND locale.code = $2`,
		input.PostID, input.Locale, input.ExpectedSharedRevisionID, input.ExpectedLocaleRevisionID)
	require.NoError(t, err)

	var weighted bool

	err = conn.QueryRow(ctx, `SELECT search_vector @@ to_tsquery(search_config, 'comet:A & planet:B & galaxy:C')
		FROM public.search_documents WHERE subject_kind = 1 AND subject_id = $1`, input.PostID).Scan(&weighted)
	require.NoError(t, err)
	require.True(t, weighted)

	assertPostSearchProjectionShape(t, fixture.database, input)
}

func assertPostSearchProjectionShape(
	t *testing.T, database acceptanceDatabaseFixture, input sqlgen.PublishPostPointersParams,
) {
	t.Helper()

	for _, attempt := range []struct {
		set   string
		state string
	}{
		{set: "author_id = subject_id", state: "23514"},
		{set: "tag_id = subject_id", state: "23514"},
		{set: "post_id = NULL", state: "23514"},
		{set: "subject_id = uuidv7()", state: "23514"},
		{set: "subject_priority = 20", state: "23514"},
		{set: "post_global_revision_id = uuidv7()", state: "23503"},
		{set: "post_locale_revision_id = uuidv7()", state: "23503"},
		{set: "locale = 'uk-UA', search_config = (SELECT search_config FROM public.locales WHERE code = 'uk-UA')",
			state: "23503"},
	} {
		_, err := database.connection.Exec(t.Context(), "UPDATE public.search_documents SET "+attempt.set+
			" WHERE subject_kind = 1 AND subject_id = $1", input.PostID)
		requireJobSQLState(t, err, attempt.state)
	}
}

func TestPostSearchProjectionUpgradePreservesAuthorsAndTags(t *testing.T) {
	t.Parallel()

	database, _ := createAuthorForTranslationAcceptanceAt(t, acceptanceBeforePostSearch)
	requireAuthorFixtureSchema(t, database.connection, "20261113001300")
	tag, err := insertTagSchemaFixture(t, database, "Astronomy", "Astronomy", string(locale.English))
	require.NoError(t, err)
	rows, err := sqlgen.New(database.connection).RefreshTagSearchDocuments(t.Context(),
		sqlgen.RefreshTagSearchDocumentsParams{
			TagID: tag.tagID, Locale: pgtype.Text{Valid: false, String: ""},
		})
	require.NoError(t, err)
	require.EqualValues(t, 1, rows)

	before := existingMetadataProjection(t, database)
	applyAcceptanceMigrations(t, database.address, acceptanceNextMigration)
	requireAuthorFixtureSchema(t, database.connection, "20261113001400")
	require.JSONEq(t, before, existingMetadataProjection(t, database))
}

func existingMetadataProjection(t *testing.T, database acceptanceDatabaseFixture) string {
	t.Helper()

	var document string

	var count int

	err := database.connection.QueryRow(t.Context(), `SELECT count(*),
		jsonb_agg(to_jsonb(projection) - 'post_id' - 'post_global_revision_id' - 'post_locale_revision_id'
			ORDER BY subject_kind, subject_id, locale)::text
		FROM public.search_documents AS projection WHERE subject_kind IN (2, 3)`).Scan(&count, &document)
	require.NoError(t, err)
	require.Equal(t, 2, count)

	return document
}
