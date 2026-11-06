//go:build integration

package postgres_test

import (
	"fmt"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type tagSchemaFixture struct {
	tagID, globalID, localID, changeID pgtype.UUID
}

func TestTagSchemaEnforcesCaseSensitiveIdentifiersAndRequiredTitles(t *testing.T) {
	t.Parallel()

	database := newAcceptanceDatabaseFixture(t)
	_, err := database.connection.Exec(t.Context(), userFixtureSQL)
	require.NoError(t, err)

	_, err = insertTagSchemaFixture(t, database, "Go_18", "  Go 🚀  ", "en-US")
	require.NoError(t, err)
	_, err = insertTagSchemaFixture(t, database, "go_18", "Мова", "uk-UA")
	require.NoError(t, err)

	_, err = insertTagSchemaFixture(t, database, "Go_18", "Duplicate", "uk-UA")
	requireJobSQLState(t, err, "23505")
	_, err = insertTagSchemaFixture(t, database, "go-lang", "Wrong identifier", "en-US")
	requireJobSQLState(t, err, "23514")
	_, err = insertTagSchemaFixture(t, database, "blank", " \t\n\u00a0", "en-US")
	requireJobSQLState(t, err, "23514")
	_, err = insertTagSchemaFixture(t, database, "unknown", "Unknown locale", "xx-XX")
	requireJobSQLState(t, err, "23503")
}

func TestTagSchemaRequiresMatchingHeadsAndImmutableSnapshots(t *testing.T) {
	t.Parallel()

	database := newAcceptanceDatabaseFixture(t)
	_, err := database.connection.Exec(t.Context(), userFixtureSQL)
	require.NoError(t, err)
	tag, err := insertTagSchemaFixture(t, database, "example", "Original", "en-US")
	require.NoError(t, err)

	_, err = database.connection.Exec(t.Context(), "UPDATE public.tags SET identifier = 'edited' WHERE id = $1", tag.tagID)
	requireJobSQLState(t, err, "23514")
	_, err = database.connection.Exec(t.Context(),
		"UPDATE public.tag_translations SET title = 'changed' WHERE tag_id = $1", tag.tagID)
	requireJobSQLState(t, err, "23514")
	_, err = database.connection.Exec(t.Context(),
		"UPDATE public.tags SET row_version = 3, current_revision_id = uuidv7() WHERE id = $1", tag.tagID)
	requireJobSQLState(t, err, "23514")
	_, err = database.connection.Exec(t.Context(),
		"UPDATE public.tag_revisions SET identifier = 'altered' WHERE id = $1", tag.globalID)
	requireJobSQLState(t, err, "23514")
	_, err = database.connection.Exec(t.Context(),
		"DELETE FROM public.tag_translation_revisions WHERE id = $1", tag.localID)
	requireJobSQLState(t, err, "23514")
}

func TestTagSchemaRestoreSourceOwnsExactLocale(t *testing.T) {
	t.Parallel()

	database := newAcceptanceDatabaseFixture(t)
	_, err := database.connection.Exec(t.Context(), userFixtureSQL)
	require.NoError(t, err)
	tag, err := insertTagSchemaFixture(t, database, "main", "Original", "en-US")
	require.NoError(t, err)
	other, err := insertTagSchemaFixture(t, database, "other", "Foreign", "en-US")
	require.NoError(t, err)
	ukrainian := insertTagSchemaSecondLocale(t, database, tag.tagID)

	err = restoreTagSchemaTitle(t, database, tag.tagID, other.changeID, "Original")
	requireJobSQLState(t, err, "23514")
	err = restoreTagSchemaTitle(t, database, tag.tagID, ukrainian, "Original")
	requireJobSQLState(t, err, "23514")
	err = restoreTagSchemaTitle(t, database, tag.tagID, tag.changeID, "Wrong title")
	requireJobSQLState(t, err, "23514")
	require.NoError(t, restoreTagSchemaTitle(t, database, tag.tagID, tag.changeID, "Original"))

	var version int64

	err = database.connection.QueryRow(t.Context(),
		"SELECT row_version FROM public.tag_translations WHERE tag_id = $1 AND locale = 'en-US'", tag.tagID).Scan(&version)
	require.NoError(t, err)
	assert.EqualValues(t, 2, version)
}

func TestTagSchemaRestoreSourceOwnsSharedRevision(t *testing.T) {
	t.Parallel()

	database := newAcceptanceDatabaseFixture(t)
	_, err := database.connection.Exec(t.Context(), userFixtureSQL)
	require.NoError(t, err)
	tag, err := insertTagSchemaFixture(t, database, "owned", "Original", "en-US")
	require.NoError(t, err)
	other, err := insertTagSchemaFixture(t, database, "other", "Foreign", "en-US")
	require.NoError(t, err)

	err = restoreTagSchemaShared(t, database, tag.tagID, other.changeID, "owned")
	requireJobSQLState(t, err, "23514")
	err = restoreTagSchemaShared(t, database, tag.tagID, tag.changeID, "wrong")
	requireJobSQLState(t, err, "23514")
	require.NoError(t, restoreTagSchemaShared(t, database, tag.tagID, tag.changeID, "owned"))
}

func insertTagSchemaFixture(
	t *testing.T, database acceptanceDatabaseFixture, identifier, title, localeCode string,
) (tagSchemaFixture, error) {
	t.Helper()

	var tag tagSchemaFixture

	err := database.connection.QueryRow(t.Context(), `WITH ids AS (
        SELECT uuidv7() AS tag_id, uuidv7() AS shared_id, uuidv7() AS local_id
    ), change AS (
        INSERT INTO public.metadata_changes (id, actor_id, subject_kind, action, origin, command_id)
        VALUES (uuidv7(), $1, 2, 1, 1, gen_random_uuid()) RETURNING id
    ), head AS (
        INSERT INTO public.tags (id, identifier, row_version, current_revision_id)
        SELECT tag_id, $2, 1, shared_id FROM ids RETURNING id
    ), global_snapshot AS (
        INSERT INTO public.tag_revisions (id, tag_id, row_version, change_id, identifier)
        SELECT ids.shared_id, head.id, 1, change.id, $2 FROM ids CROSS JOIN head CROSS JOIN change
    ), locale_head AS (
        INSERT INTO public.tag_translations (tag_id, locale, title, origin, row_version, current_revision_id)
        SELECT head.id, $3, $4, 1, 1, ids.local_id FROM ids CROSS JOIN head RETURNING tag_id
    ), locale_snapshot AS (
        INSERT INTO public.tag_translation_revisions (id, tag_id, locale, row_version, change_id, title)
        SELECT ids.local_id, locale_head.tag_id, $3, 1, change.id, $4
        FROM ids CROSS JOIN locale_head CROSS JOIN change
    )
    SELECT ids.tag_id, ids.shared_id, ids.local_id, change.id FROM ids CROSS JOIN change`,
		acceptanceActorID, identifier, localeCode, title).
		Scan(&tag.tagID, &tag.globalID, &tag.localID, &tag.changeID)
	if err != nil {
		return tag, fmt.Errorf("insert tag fixture: %w", err)
	}

	return tag, nil
}

func insertTagSchemaSecondLocale(t *testing.T, database acceptanceDatabaseFixture, tagID pgtype.UUID) pgtype.UUID {
	t.Helper()

	var changeID pgtype.UUID

	err := database.connection.QueryRow(t.Context(), `WITH change AS (
        INSERT INTO public.metadata_changes (id, actor_id, subject_kind, action, origin, command_id)
        VALUES (uuidv7(), $1, 2, 2, 1, gen_random_uuid()) RETURNING id
    ), head AS (
        INSERT INTO public.tag_translations (tag_id, locale, title, origin, row_version, current_revision_id)
        VALUES ($2, 'uk-UA', 'Назва', 1, 1, uuidv7()) RETURNING current_revision_id
    ), snapshot AS (
        INSERT INTO public.tag_translation_revisions (id, tag_id, locale, row_version, change_id, title)
        SELECT head.current_revision_id, $2, 'uk-UA', 1, change.id, 'Назва' FROM head CROSS JOIN change
    )
    SELECT id FROM change`, acceptanceActorID, tagID).Scan(&changeID)
	require.NoError(t, err)

	return changeID
}

func restoreTagSchemaTitle(
	t *testing.T, database acceptanceDatabaseFixture, tagID, source pgtype.UUID, title string,
) error {
	t.Helper()

	_, err := database.connection.Exec(t.Context(), `WITH change AS (
        INSERT INTO public.metadata_changes
            (id, actor_id, subject_kind, action, origin, command_id, restored_from_change_id)
        VALUES (uuidv7(), $1, 2, 3, 1, gen_random_uuid(), $2) RETURNING id
    ), head AS (
        UPDATE public.tag_translations SET title = $4, row_version = row_version + 1, current_revision_id = uuidv7()
        WHERE tag_id = $3 AND locale = 'en-US' RETURNING current_revision_id, row_version, title
    )
    INSERT INTO public.tag_translation_revisions (id, tag_id, locale, row_version, change_id, title)
    SELECT head.current_revision_id, $3, 'en-US', head.row_version, change.id, head.title FROM head CROSS JOIN change`,
		acceptanceActorID, source, tagID, title)
	if err != nil {
		return fmt.Errorf("restore tag title fixture: %w", err)
	}

	return nil
}

func restoreTagSchemaShared(
	t *testing.T, database acceptanceDatabaseFixture, tagID, source pgtype.UUID, identifier string,
) error {
	t.Helper()

	_, err := database.connection.Exec(t.Context(), `WITH change AS (
        INSERT INTO public.metadata_changes
            (id, actor_id, subject_kind, action, origin, command_id, restored_from_change_id)
        VALUES (uuidv7(), $1, 2, 3, 1, gen_random_uuid(), $2) RETURNING id
    ), head AS (
        UPDATE public.tags SET identifier = $4, row_version = row_version + 1, current_revision_id = uuidv7()
        WHERE id = $3 RETURNING current_revision_id, row_version, identifier
    )
    INSERT INTO public.tag_revisions (id, tag_id, row_version, change_id, identifier)
    SELECT head.current_revision_id, $3, head.row_version, change.id, head.identifier FROM head CROSS JOIN change`,
		acceptanceActorID, source, tagID, identifier)
	if err != nil {
		return fmt.Errorf("restore shared tag fixture: %w", err)
	}

	return nil
}
