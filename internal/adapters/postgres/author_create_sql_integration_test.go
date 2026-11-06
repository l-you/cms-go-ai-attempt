//go:build integration

package postgres_test

import (
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/core/identifier"
)

func TestAuthorCreateSQLPersistsGlobalAndLocaleHistory(t *testing.T) {
	t.Parallel()

	database := newAcceptanceDatabaseFixture(t)
	connection := database.connection
	_, err := connection.Exec(t.Context(), userFixtureSQL)
	require.NoError(t, err)

	params := authorCreateSQLParams(t)
	created, err := sqlgen.New(connection).CreateAuthorWithInitialTranslation(t.Context(), params)
	require.NoError(t, err)
	assert.Equal(t, params.AuthorID, created.AuthorID)
	assert.Equal(t, params.GlobalRevisionID, created.GlobalRevisionID)
	assert.Equal(t, params.LocaleRevisionID, created.LocaleRevisionID)

	var slug, code string

	var bio pgtype.Text

	err = connection.QueryRow(t.Context(), `SELECT a.slug, local.locale, local.bio
        FROM public.authors AS a
        JOIN public.author_revisions AS global_rev ON global_rev.id = a.current_revision_id
        JOIN public.author_translations AS local ON local.author_id = a.id
        JOIN public.author_translation_revisions AS local_rev ON local_rev.id = local.current_revision_id
        WHERE a.id = $1 AND global_rev.change_id = $2 AND local_rev.change_id = $2`,
		params.AuthorID, params.ChangeID).Scan(&slug, &code, &bio)
	require.NoError(t, err)
	assert.Equal(t, params.Slug, slug)
	assert.Equal(t, params.Locale, code)
	assert.Equal(t, params.Bio, bio)
}

func TestAuthorCreateSQLRollsBackInvalidLocaleAndDuplicateCommand(t *testing.T) {
	t.Parallel()

	database := newAcceptanceDatabaseFixture(t)
	connection := database.connection
	_, err := connection.Exec(t.Context(), userFixtureSQL)
	require.NoError(t, err)

	params := authorCreateSQLParams(t)
	params.Locale = "en-GB"
	queries := sqlgen.New(connection)
	_, err = queries.CreateAuthorWithInitialTranslation(t.Context(), params)
	requireJobSQLState(t, err, "23503")

	var orphaned int

	err = connection.QueryRow(t.Context(),
		"SELECT count(*) FROM public.metadata_changes WHERE id = $1", params.ChangeID).Scan(&orphaned)
	require.NoError(t, err)
	assert.Zero(t, orphaned)

	params.Locale = schemaAuthorEnglish
	_, err = queries.CreateAuthorWithInitialTranslation(t.Context(), params)
	require.NoError(t, err)

	params.AuthorID = newAuthorSQLID(t)
	params.ChangeID = newAuthorSQLID(t)
	params.GlobalRevisionID = newAuthorSQLID(t)
	params.LocaleRevisionID = newAuthorSQLID(t)
	params.Slug = "another-author"
	_, err = queries.CreateAuthorWithInitialTranslation(t.Context(), params)
	requireJobSQLState(t, err, "23505")
}

func authorCreateSQLParams(t *testing.T) sqlgen.CreateAuthorWithInitialTranslationParams {
	t.Helper()

	var actor pgtype.UUID

	require.NoError(t, actor.Scan(acceptanceActorID))

	var absentAvatar pgtype.UUID

	return sqlgen.CreateAuthorWithInitialTranslationParams{
		ActorID: actor, UserID: actor, AuthorID: newAuthorSQLID(t), ChangeID: newAuthorSQLID(t),
		GlobalRevisionID: newAuthorSQLID(t), LocaleRevisionID: newAuthorSQLID(t), CommandID: newAuthorSQLID(t),
		Slug: "author-sql", Locale: schemaAuthorEnglish, Name: "Ada",
		AvatarID: absentAvatar, Bio: pgtype.Text{String: "", Valid: true},
	}
}

func newAuthorSQLID(t *testing.T) pgtype.UUID {
	t.Helper()

	id, err := identifier.NewV7(time.Now())
	require.NoError(t, err)

	return pgtype.UUID{Bytes: id.Bytes(), Valid: true}
}
