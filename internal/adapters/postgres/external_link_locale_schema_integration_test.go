//go:build integration

package postgres_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/locale"
)

func TestExternalLinkLocaleSchemaRequiresTitleAndRegisteredScope(t *testing.T) {
	t.Parallel()

	database := newAcceptanceDatabaseFixture(t)
	_, err := database.connection.Exec(t.Context(), userFixtureSQL)
	require.NoError(t, err)
	shared, err := insertExternalLinkSchema(t.Context(), database.connection, "https://example.com/localized")
	require.NoError(t, err)
	initial, err := insertExternalLinkLocale(t.Context(), database.connection, shared, locale.English, "  Назва 🚀  ")
	require.NoError(t, err)
	assert.EqualValues(t, 1, initial.version)

	var englishTitle string

	err = database.connection.QueryRow(t.Context(),
		"SELECT title FROM public.external_link_translation_revisions WHERE id = $1", initial.revisionID).Scan(&englishTitle)
	require.NoError(t, err)
	assert.Equal(t, "  Назва 🚀  ", englishTitle)
	_, err = insertExternalLinkLocale(t.Context(), database.connection, shared, locale.English, "Duplicate")
	requireJobSQLState(t, err, "23505")
	_, err = insertExternalLinkLocale(t.Context(), database.connection, shared, locale.Ukrainian, " \t\n\u00a0")
	requireJobSQLState(t, err, "23514")
	_, err = insertExternalLinkLocale(t.Context(), database.connection, shared, locale.Code("xx-XX"), "Unknown")
	requireJobSQLState(t, err, "23503")
	_, err = insertExternalLinkLocale(t.Context(), database.connection, shared, locale.Ukrainian, "Українська")
	require.NoError(t, err)
	_, err = database.connection.Exec(t.Context(), "UPDATE public.locales SET enabled = false WHERE code = 'uk-UA'")
	require.NoError(t, err)

	var stored string

	err = database.connection.QueryRow(t.Context(),
		"SELECT title FROM public.external_link_translations WHERE external_link_id = $1 AND locale = 'uk-UA'",
		shared.linkID).Scan(&stored)
	require.NoError(t, err)
	assert.Equal(t, "Українська", stored)
}

func TestExternalLinkLocaleSchemaRequiresImmutableMatchingHeads(t *testing.T) {
	t.Parallel()

	database := newAcceptanceDatabaseFixture(t)
	_, err := database.connection.Exec(t.Context(), userFixtureSQL)
	require.NoError(t, err)
	shared, err := insertExternalLinkSchema(t.Context(), database.connection, "https://example.com/locale-head")
	require.NoError(t, err)
	initial, err := insertExternalLinkLocale(t.Context(), database.connection, shared, locale.English, "Original")
	require.NoError(t, err)

	for _, statement := range []string{
		"UPDATE public.external_link_translations SET title = 'Wrong' WHERE external_link_id = $1",
		"UPDATE public.external_link_translations SET origin = 3 WHERE external_link_id = $1",
		"UPDATE public.external_link_translations SET row_version = 3 WHERE external_link_id = $1",
	} {
		_, err = database.connection.Exec(t.Context(), statement, shared.linkID)
		requireJobSQLState(t, err, "23514")
	}

	_, err = database.connection.Exec(t.Context(),
		"UPDATE public.external_link_translation_revisions SET title = 'Changed' WHERE id = $1", initial.revisionID)
	requireJobSQLState(t, err, "23514")
	_, err = database.connection.Exec(t.Context(),
		"DELETE FROM public.external_link_translation_revisions WHERE id = $1", initial.revisionID)
	requireJobSQLState(t, err, "23514")
	_, err = database.connection.Exec(t.Context(), "TRUNCATE public.external_link_translation_revisions CASCADE")
	requireJobSQLState(t, err, "23514")
}

func TestExternalLinkLocaleSchemaUpgradesRetainedSharedTargets(t *testing.T) {
	t.Parallel()

	database := newAcceptanceDatabaseFixtureAt(t, acceptanceBeforeTagWrite)

	const stepsToSharedLinks = 3

	for range stepsToSharedLinks {
		applyAcceptanceMigrations(t, database.address, acceptanceNextMigration)
	}

	requireAuthorFixtureSchema(t, database.connection, "20261107000300")
	_, err := database.connection.Exec(t.Context(), userFixtureSQL)
	require.NoError(t, err)
	shared, err := insertExternalLinkSchema(t.Context(), database.connection, "https://example.com/before-titles")
	require.NoError(t, err)

	var before, after string

	query := "SELECT row_to_json(link)::text FROM public.external_links AS link WHERE id = $1"
	require.NoError(t, database.connection.QueryRow(t.Context(), query, shared.linkID).Scan(&before))
	applyAcceptanceMigrations(t, database.address, acceptanceNextMigration)
	requireAuthorFixtureSchema(t, database.connection, "20261107000400")
	require.NoError(t, database.connection.QueryRow(t.Context(), query, shared.linkID).Scan(&after))
	assert.JSONEq(t, before, after)

	initial, err := insertExternalLinkLocale(t.Context(), database.connection, shared, locale.Ukrainian, "Збережена назва")
	require.NoError(t, err)
	assert.EqualValues(t, 1, initial.version)
}

func TestExternalLinkLocaleSchemaRejectsMismatchedSnapshotFields(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name, snapshotTitle string
		origin              int16
	}{
		{name: "title", snapshotTitle: "Different snapshot", origin: 1},
		{name: "origin", snapshotTitle: "Current title", origin: 3},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			fixture := newExternalLinkLocalesFixture(t)
			_, err := fixture.database.connection.Exec(t.Context(), `WITH change AS (
                INSERT INTO public.metadata_changes
                    (id, actor_id, subject_kind, action, origin, command_id)
                VALUES (uuidv7(), $1, 3, 2, 1, gen_random_uuid()) RETURNING id
            ), head AS (
                UPDATE public.external_link_translations SET title = 'Current title', origin = $3,
                    row_version = row_version + 1, current_revision_id = uuidv7()
                WHERE external_link_id = $2 AND locale = 'en-US'
                RETURNING current_revision_id, row_version
            ) INSERT INTO public.external_link_translation_revisions
                (id, external_link_id, locale, row_version, change_id, title)
            SELECT head.current_revision_id, $2, 'en-US', head.row_version, change.id, $4
            FROM head CROSS JOIN change`, acceptanceActorID, fixture.shared.linkID, test.origin, test.snapshotTitle)
			requireJobSQLState(t, err, "23514")
			assertExternalLinkLocaleHead(t, fixture, locale.English, "Original", 1)
		})
	}
}
