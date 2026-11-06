//go:build integration

package postgres_test

import (
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

func TestTagSearchProjectionUsesExactRevisionsAndLegacyRanking(t *testing.T) {
	t.Parallel()

	database, tag := newTagSearchFixture(t)
	queries := sqlgen.New(database.connection)
	params := sqlgen.RefreshTagSearchDocumentsParams{
		TagID: tag.tagID, Locale: pgtype.Text{String: string(locale.English), Valid: true},
	}
	refreshed, err := queries.RefreshTagSearchDocuments(t.Context(), params)
	require.NoError(t, err)
	require.EqualValues(t, 1, refreshed)

	var title, body, dictionary string

	var priority int16

	var titleMatches, identifierMatches, exact bool

	err = database.connection.QueryRow(t.Context(), `SELECT display_title, body_text, search_config::text,
        subject_priority, search_vector @@ plainto_tsquery('english', 'write'),
        search_vector @@ plainto_tsquery('english', 'rust'),
        tag_global_revision_id = $2 AND tag_locale_revision_id = $3
        FROM public.search_documents WHERE subject_kind = 3 AND subject_id = $1 AND locale = 'en-US'`,
		tag.tagID, tag.globalID, tag.localID).
		Scan(&title, &body, &dictionary, &priority, &titleMatches, &identifierMatches, &exact)
	require.NoError(t, err)
	assert.Equal(t, "Writing", title)
	assert.Equal(t, "Rust", body)
	assert.Equal(t, "english", dictionary)
	assert.EqualValues(t, 15, priority)
	assert.True(t, titleMatches)
	assert.True(t, identifierMatches)
	assert.True(t, exact)

	assertTagSearchRejectsWrongReferences(t, database, tag)
}

func TestTagSearchProjectionRemovesDisabledAndRetiredLocales(t *testing.T) {
	t.Parallel()

	database, tag := newTagSearchFixture(t)
	insertTagSchemaSecondLocale(t, database, tag.tagID)
	queries := sqlgen.New(database.connection)

	var allLocales pgtype.Text

	params := sqlgen.RefreshTagSearchDocumentsParams{TagID: tag.tagID, Locale: allLocales}
	refreshed, err := queries.RefreshTagSearchDocuments(t.Context(), params)
	require.NoError(t, err)
	require.EqualValues(t, 2, refreshed)
	assertTagSearchLocales(t, database, tag, []string{string(locale.English), string(locale.Ukrainian)})

	_, err = database.connection.Exec(t.Context(), "UPDATE public.locales SET enabled = false WHERE code = 'uk-UA'")
	require.NoError(t, err)
	refreshed, err = queries.RefreshTagSearchDocuments(t.Context(), params)
	require.NoError(t, err)
	require.EqualValues(t, 1, refreshed)
	assertTagSearchLocales(t, database, tag, []string{string(locale.English)})

	retireTagSearchFixture(t, database, tag)
	refreshed, err = queries.RefreshTagSearchDocuments(t.Context(), params)
	require.NoError(t, err)
	assert.Zero(t, refreshed)
	assertTagSearchLocales(t, database, tag, nil)
}

func TestTagSearchMigrationPreservesAuthorProjection(t *testing.T) {
	t.Parallel()

	database, author := createAuthorForTranslationAcceptanceAt(t, acceptanceBeforeTagSearch)
	requireAuthorFixtureSchema(t, database.connection, "20261106001200")
	applyAcceptanceMigrations(t, database.address, acceptanceNextMigration)
	requireAuthorFixtureSchema(t, database.connection, "20261106001300")

	var exact bool

	err := database.connection.QueryRow(t.Context(), `SELECT author_global_revision_id = $2
        AND author_locale_revision_id = $3 AND subject_priority = 20 AND tag_id IS NULL
        FROM public.search_documents WHERE subject_kind = 2 AND subject_id = $1`,
		author.AuthorID, author.GlobalRevisionID, author.LocaleRevisionID).Scan(&exact)
	require.NoError(t, err)
	assert.True(t, exact)
}

func newTagSearchFixture(t *testing.T) (acceptanceDatabaseFixture, tagSchemaFixture) {
	t.Helper()

	database := newAcceptanceDatabaseFixture(t)
	_, err := database.connection.Exec(t.Context(), userFixtureSQL)
	require.NoError(t, err)
	tag, err := insertTagSchemaFixture(t, database, "Rust", "Writing", string(locale.English))
	require.NoError(t, err)

	return database, tag
}

func assertTagSearchRejectsWrongReferences(t *testing.T, database acceptanceDatabaseFixture, tag tagSchemaFixture) {
	t.Helper()

	foreign, err := insertTagSchemaFixture(t, database, "foreign", "Foreign", string(locale.English))
	require.NoError(t, err)
	_, err = database.connection.Exec(t.Context(), `UPDATE public.search_documents SET tag_locale_revision_id = $2
        WHERE subject_kind = 3 AND subject_id = $1`, tag.tagID, foreign.localID)
	requireJobSQLState(t, err, "23503")
	_, err = database.connection.Exec(t.Context(), `UPDATE public.search_documents SET tag_global_revision_id = $2
        WHERE subject_kind = 3 AND subject_id = $1`, tag.tagID, foreign.globalID)
	requireJobSQLState(t, err, "23503")
	_, err = database.connection.Exec(t.Context(), `UPDATE public.search_documents SET author_id = subject_id
        WHERE subject_kind = 3 AND subject_id = $1`, tag.tagID)
	requireJobSQLState(t, err, "23514")
	_, err = database.connection.Exec(t.Context(), `UPDATE public.search_documents SET tag_global_version = NULL
        WHERE subject_kind = 3 AND subject_id = $1`, tag.tagID)
	requireJobSQLState(t, err, "23514")
}

func assertTagSearchLocales(t *testing.T, database acceptanceDatabaseFixture, tag tagSchemaFixture, expected []string) {
	t.Helper()

	var codes []string

	err := database.connection.QueryRow(t.Context(), `SELECT array_agg(locale ORDER BY locale)
        FROM public.search_documents WHERE subject_kind = 3 AND subject_id = $1`, tag.tagID).Scan(&codes)
	require.NoError(t, err)
	assert.Equal(t, expected, codes)
}

func retireTagSearchFixture(t *testing.T, database acceptanceDatabaseFixture, tag tagSchemaFixture) {
	t.Helper()

	_, err := database.connection.Exec(t.Context(), `WITH change AS (
        INSERT INTO public.metadata_changes (id, actor_id, subject_kind, action, origin, command_id)
        VALUES (uuidv7(), $1, 2, 4, 1, gen_random_uuid()) RETURNING id
    ), head AS (
        UPDATE public.tags SET deleted_at = statement_timestamp(), updated_at = statement_timestamp(),
            row_version = row_version + 1, current_revision_id = uuidv7()
        WHERE id = $2 RETURNING id, current_revision_id, row_version, identifier, deleted_at
    )
    INSERT INTO public.tag_revisions (id, tag_id, row_version, change_id, identifier, deleted_at)
    SELECT head.current_revision_id, head.id, head.row_version, change.id, head.identifier, head.deleted_at
    FROM head CROSS JOIN change`, acceptanceActorID, tag.tagID)
	require.NoError(t, err)
}
