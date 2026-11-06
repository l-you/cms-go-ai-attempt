//go:build integration

package postgres_test

import (
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
)

func TestAuthorTranslationSQLSavesAndRestoresExactLocale(t *testing.T) {
	t.Parallel()

	database, initial := createAuthorForTranslationSQL(t)
	queries := sqlgen.New(database.connection)
	edit := authorTranslationSQLParams(t, initial, 1)
	edit.Name = "Edited name"
	saved, err := queries.SaveAuthorTranslationRevision(t.Context(), edit)
	require.NoError(t, err)
	assert.EqualValues(t, 2, saved.RowVersion)
	assert.Equal(t, edit.RevisionID, saved.RevisionID)

	restore := authorTranslationSQLParams(t, initial, 2)
	restore.SourceChangeID = initial.ChangeID
	restore.Name = "Ignore edit fields during restore"
	restored, err := queries.SaveAuthorTranslationRevision(t.Context(), restore)
	require.NoError(t, err)
	assert.EqualValues(t, 3, restored.RowVersion)

	var currentName string

	var changeSource pgtype.UUID

	var globalVersion int64

	err = database.connection.QueryRow(t.Context(), `SELECT local.name, change.restored_from_change_id, author.row_version
        FROM public.author_translations AS local
        JOIN public.authors AS author ON author.id = local.author_id
        JOIN public.metadata_changes AS change ON change.id = $3
        WHERE local.author_id = $1 AND local.locale = $2`,
		initial.AuthorID, initial.Locale, restore.ChangeID).Scan(&currentName, &changeSource, &globalVersion)
	require.NoError(t, err)
	assert.Equal(t, initial.Name, currentName)
	assert.Equal(t, initial.ChangeID, changeSource)
	assert.EqualValues(t, 1, globalVersion)
}

func TestAuthorTranslationSQLRejectsStaleVersionWithoutHistory(t *testing.T) {
	t.Parallel()

	database, initial := createAuthorForTranslationSQL(t)
	queries := sqlgen.New(database.connection)
	first := authorTranslationSQLParams(t, initial, 1)
	_, err := queries.SaveAuthorTranslationRevision(t.Context(), first)
	require.NoError(t, err)

	stale := authorTranslationSQLParams(t, initial, 1)
	stale.Name = "Stale name"
	_, err = queries.SaveAuthorTranslationRevision(t.Context(), stale)
	require.ErrorIs(t, err, pgx.ErrNoRows)

	var changes, revisions int

	err = database.connection.QueryRow(t.Context(), `SELECT
        (SELECT count(*) FROM public.metadata_changes WHERE id = $1),
        (SELECT count(*) FROM public.author_translation_revisions WHERE id = $2)`,
		stale.ChangeID, stale.RevisionID).Scan(&changes, &revisions)
	require.NoError(t, err)
	assert.Zero(t, changes)
	assert.Zero(t, revisions)
}

func createAuthorForTranslationSQL(
	t *testing.T,
) (acceptanceDatabaseFixture, sqlgen.CreateAuthorWithInitialTranslationParams) {
	t.Helper()

	database := newAcceptanceDatabaseFixture(t)
	_, err := database.connection.Exec(t.Context(), userFixtureSQL)
	require.NoError(t, err)
	initial := authorCreateSQLParams(t)
	_, err = sqlgen.New(database.connection).CreateAuthorWithInitialTranslation(t.Context(), initial)
	require.NoError(t, err)

	return database, initial
}

func authorTranslationSQLParams(
	t *testing.T, initial sqlgen.CreateAuthorWithInitialTranslationParams, expected int64,
) sqlgen.SaveAuthorTranslationRevisionParams {
	t.Helper()

	var absentSource pgtype.UUID

	return sqlgen.SaveAuthorTranslationRevisionParams{
		AuthorID: initial.AuthorID, Locale: initial.Locale, ExpectedVersion: expected,
		ActorID: initial.ActorID, CommandID: newAuthorSQLID(t),
		ChangeID: newAuthorSQLID(t), SourceChangeID: absentSource,
		RevisionID: newAuthorSQLID(t), Name: "Updated author name", Bio: initial.Bio,
	}
}
