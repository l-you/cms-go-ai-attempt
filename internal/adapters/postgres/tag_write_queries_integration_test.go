//go:build integration

package postgres_test

import (
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

func TestTagWriteQueriesSharedNoopAndRestoreScope(t *testing.T) {
	t.Parallel()

	database, tag := newTagSearchFixture(t)
	transaction, err := database.connection.Begin(t.Context())
	require.NoError(t, err)

	defer rollbackProvisionWriter(t, transaction)

	queries := sqlgen.New(transaction)
	parameters := tagSharedSQLParameters(t, tag)
	parameters.Identifier = "Rust"
	row, err := queries.SaveTagSharedRevision(t.Context(), parameters)
	require.NoError(t, err)
	require.True(t, row.Unchanged)
	require.Equal(t, tag.globalID, row.RevisionID)

	parameters.Identifier = "Renamed"
	row, err = queries.SaveTagSharedRevision(t.Context(), parameters)
	require.NoError(t, err)
	require.False(t, row.Unchanged)
	require.EqualValues(t, 2, row.RowVersion)
	require.Equal(t, parameters.RevisionID, row.RevisionID)
	_, err = queries.SaveTagSharedRevision(t.Context(), parameters)
	require.ErrorIs(t, err, pgx.ErrNoRows)

	foreign, err := insertTagSchemaFixture(t, database, "foreign_tag", "Other", "en-US")
	require.NoError(t, err)

	parameters.ExpectedRevisionID, parameters.ExpectedVersion = row.RevisionID, row.RowVersion
	parameters.ActionCode, parameters.SourceRevisionID = 3, foreign.globalID
	_, err = queries.SaveTagSharedRevision(t.Context(), parameters)
	require.ErrorIs(t, err, pgx.ErrNoRows)

	parameters.SourceRevisionID, parameters.RevisionID = tag.globalID, newAuthorSQLID(t)
	parameters.ChangeID, parameters.CommandID = newAuthorSQLID(t), newAuthorSQLID(t)
	row, err = queries.SaveTagSharedRevision(t.Context(), parameters)
	require.NoError(t, err)
	require.False(t, row.Unchanged)
	require.EqualValues(t, 3, row.RowVersion)

	var name string

	require.NoError(t, transaction.QueryRow(t.Context(),
		"SELECT identifier FROM public.tags WHERE id = $1", tag.tagID).Scan(&name))
	require.Equal(t, "Rust", name)
	_, err = transaction.Exec(t.Context(), "SET CONSTRAINTS ALL IMMEDIATE")
	require.NoError(t, err)
}

func tagSharedSQLParameters(t *testing.T, tag tagSchemaFixture) sqlgen.SaveTagSharedRevisionParams {
	t.Helper()

	var actor pgtype.UUID

	require.NoError(t, actor.Scan(acceptanceActorID))

	return sqlgen.SaveTagSharedRevisionParams{
		TagID: tag.tagID, ExpectedRevisionID: tag.globalID, ExpectedVersion: 1, Identifier: "Renamed",
		ActionCode: 2, SourceRevisionID: pgtype.UUID{Bytes: [16]byte{}, Valid: false},
		RevisionID: newAuthorSQLID(t), ChangeID: newAuthorSQLID(t), ActorID: actor, CommandID: newAuthorSQLID(t),
	}
}

func TestTagWriteQueriesLocalizedHeadsAndRestoreScope(t *testing.T) {
	t.Parallel()

	database, tag := newTagSearchFixture(t)
	foreign, err := insertTagSchemaFixture(t, database, "other_tag", "Other title", "en-US")
	require.NoError(t, err)
	transaction, err := database.connection.Begin(t.Context())
	require.NoError(t, err)

	defer rollbackProvisionWriter(t, transaction)

	queries := sqlgen.New(transaction)
	parameters := tagLocaleSQLParameters(t, tag)
	parameters.Title = "Writing"
	row, err := queries.SaveTagTranslationRevision(t.Context(), parameters)
	require.NoError(t, err)
	require.True(t, row.Unchanged)
	require.Equal(t, tag.localID, row.RevisionID)

	parameters.Title = "Edited"
	row, err = queries.SaveTagTranslationRevision(t.Context(), parameters)
	require.NoError(t, err)
	require.False(t, row.Unchanged)
	require.EqualValues(t, 2, row.RowVersion)
	_, err = queries.SaveTagTranslationRevision(t.Context(), parameters)
	require.ErrorIs(t, err, pgx.ErrNoRows)

	parameters.ExpectedRevisionID, parameters.ExpectedVersion = row.RevisionID, row.RowVersion
	parameters.SourceRevisionID = foreign.localID
	_, err = queries.SaveTagTranslationRevision(t.Context(), parameters)
	require.ErrorIs(t, err, pgx.ErrNoRows)

	parameters.SourceRevisionID = tag.globalID
	_, err = queries.SaveTagTranslationRevision(t.Context(), parameters)
	require.ErrorIs(t, err, pgx.ErrNoRows)

	parameters.SourceRevisionID, parameters.RevisionID = tag.localID, newAuthorSQLID(t)
	parameters.ChangeID, parameters.CommandID = newAuthorSQLID(t), newAuthorSQLID(t)
	row, err = queries.SaveTagTranslationRevision(t.Context(), parameters)
	require.NoError(t, err)
	require.False(t, row.Unchanged)
	require.EqualValues(t, 3, row.RowVersion)

	var title string

	require.NoError(t, transaction.QueryRow(t.Context(),
		"SELECT title FROM public.tag_translations WHERE tag_id = $1 AND locale = 'en-US'", tag.tagID).Scan(&title))
	require.Equal(t, "Writing", title)
	_, err = transaction.Exec(t.Context(), "SET CONSTRAINTS ALL IMMEDIATE")
	require.NoError(t, err)
}

func tagLocaleSQLParameters(t *testing.T, tag tagSchemaFixture) sqlgen.SaveTagTranslationRevisionParams {
	t.Helper()

	var actor pgtype.UUID

	require.NoError(t, actor.Scan(acceptanceActorID))

	return sqlgen.SaveTagTranslationRevisionParams{
		TagID: tag.tagID, ExpectedRevisionID: tag.localID, ExpectedVersion: 1, Title: "Edited", Locale: "en-US",
		SourceRevisionID: pgtype.UUID{Bytes: [16]byte{}, Valid: false},
		RevisionID:       newAuthorSQLID(t), ChangeID: newAuthorSQLID(t), ActorID: actor, CommandID: newAuthorSQLID(t),
	}
}

func TestTagWriteQueriesAddLocaleAndRetirement(t *testing.T) {
	t.Parallel()

	database, tag := newTagSearchFixture(t)
	transaction, err := database.connection.Begin(t.Context())
	require.NoError(t, err)

	defer rollbackProvisionWriter(t, transaction)

	queries := sqlgen.New(transaction)
	localized := tagLocaleSQLParameters(t, tag)
	localized.Locale, localized.Title = string(locale.Ukrainian), "Письмо"
	localized.ExpectedRevisionID, localized.ExpectedVersion = pgtype.UUID{Bytes: [16]byte{}, Valid: false}, 0
	added, err := queries.SaveTagTranslationRevision(t.Context(), localized)
	require.NoError(t, err)
	require.EqualValues(t, 1, added.RowVersion)
	require.False(t, added.Unchanged)

	_, err = queries.SaveTagTranslationRevision(t.Context(), localized)
	require.ErrorIs(t, err, pgx.ErrNoRows)

	localized.ExpectedRevisionID, localized.ExpectedVersion = added.RevisionID, 1
	localized.SourceRevisionID = tag.localID
	_, err = queries.SaveTagTranslationRevision(t.Context(), localized)
	require.ErrorIs(t, err, pgx.ErrNoRows)

	shared := tagSharedSQLParameters(t, tag)
	shared.ActionCode = 4
	retired, err := queries.SaveTagSharedRevision(t.Context(), shared)
	require.NoError(t, err)
	require.True(t, retired.Retired)
	require.EqualValues(t, 2, retired.RowVersion)

	localized.SourceRevisionID = pgtype.UUID{Bytes: [16]byte{}, Valid: false}
	_, err = queries.SaveTagTranslationRevision(t.Context(), localized)
	require.ErrorIs(t, err, pgx.ErrNoRows)

	shared.ExpectedRevisionID, shared.ExpectedVersion = retired.RevisionID, retired.RowVersion
	shared.RevisionID, shared.ChangeID, shared.CommandID = newAuthorSQLID(t), newAuthorSQLID(t), newAuthorSQLID(t)
	shared.ActionCode, shared.SourceRevisionID = 3, tag.globalID
	restored, err := queries.SaveTagSharedRevision(t.Context(), shared)
	require.NoError(t, err)
	require.False(t, restored.Retired)
	require.EqualValues(t, 3, restored.RowVersion)
	_, err = transaction.Exec(t.Context(), "SET CONSTRAINTS ALL IMMEDIATE")
	require.NoError(t, err)
}
