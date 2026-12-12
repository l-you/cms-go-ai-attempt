//go:build integration

package postgres_test

import (
	"fmt"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"
)

const fixtureMediaAlt = "Кіт на підвіконні"
const fixtureMediaDescription = "Рядок 1\nРядок 2"

func TestMediaHistoryRestoresExactTextAndKeepsBlob(t *testing.T) {
	t.Parallel()

	database := newAcceptanceDatabaseFixture(t)
	connection := database.connection
	mediaID := seedMediaTextSubject(t, connection)
	first := appendMediaText(t, connection, mediaID, schemaAuthorUkrainian, 1, fixtureMediaAlt, nil)
	appendMediaText(t, connection, mediaID, schemaAuthorUkrainian, 2, "Новий текст", nil)
	appendMediaText(t, connection, mediaID, schemaAuthorUkrainian, 3, fixtureMediaAlt, &first)

	var alt, description, caption string

	var version, history int

	err := connection.QueryRow(t.Context(), `SELECT alt_text, description, caption, row_version,
	    (SELECT count(*) FROM public.media_translation_revisions WHERE media_id=$1)
	    FROM public.media_translations WHERE media_id=$1 AND locale=$2`, mediaID, schemaAuthorUkrainian).
		Scan(&alt, &description, &caption, &version, &history)
	require.NoError(t, err)
	require.Equal(t, fixtureMediaAlt, alt)
	require.Equal(t, fixtureMediaDescription, description)
	require.Empty(t, caption)
	require.Equal(t, 3, version)
	require.Equal(t, 3, history)

	_, err = connection.Exec(t.Context(), "DELETE FROM public.media_translation_revisions WHERE media_id=$1", mediaID)
	requireJobSQLState(t, err, "23514")
	_, err = connection.Exec(t.Context(),
		"UPDATE public.media_translations SET alt_text='unsnapshotted' WHERE media_id=$1",
		mediaID)
	requireJobSQLState(t, err, "23514")
}

func TestMediaHistoryRejectsWrongLocaleRestoreAndChangedText(t *testing.T) {
	t.Parallel()

	database := newAcceptanceDatabaseFixture(t)
	connection := database.connection
	mediaID := seedMediaTextSubject(t, connection)
	source := appendMediaText(t, connection, mediaID, schemaAuthorUkrainian, 1, fixtureMediaAlt, nil)
	appendMediaText(t, connection, mediaID, schemaAuthorEnglish, 1, "Cat on a windowsill", nil)
	requireJobSQLState(t, writeMediaText(t, connection, mediaID, schemaAuthorEnglish, 2, fixtureMediaAlt, &source),
		"23514")
	requireJobSQLState(t, writeMediaText(t, connection, mediaID, schemaAuthorUkrainian, 2, "changed", &source), "23514")
	requireJobSQLState(t, writeMediaText(t, connection, mediaID, schemaAuthorUkrainian, 3, fixtureMediaAlt, nil), "23514")
	requireJobSQLState(t, writeMediaText(t, connection, mediaID, schemaAuthorUkrainian, 2, " \t ", nil), "23514")
}

func seedMediaTextSubject(t *testing.T, connection *pgx.Conn) string {
	t.Helper()

	_, err := connection.Exec(t.Context(), userFixtureSQL)
	require.NoError(t, err)

	var blobID, mediaID string

	err = connection.QueryRow(t.Context(), mediaBlobInsert+" RETURNING id::text",
		mediaFixtureDigest(t), 42, mediaPNG, 3, 2).Scan(&blobID)
	require.NoError(t, err)
	err = connection.QueryRow(t.Context(), mediaRecordInsert+" RETURNING id::text",
		blobID, "fixture.png", acceptanceActorID).Scan(&mediaID)
	require.NoError(t, err)

	return mediaID
}

func appendMediaText(
	t *testing.T, connection *pgx.Conn, mediaID, locale string, version int, alt string, restore *string,
) string {
	t.Helper()

	require.NoError(t, writeMediaText(t, connection, mediaID, locale, version, alt, restore))

	var changeID string

	err := connection.QueryRow(t.Context(), `SELECT change_id::text FROM public.media_translation_revisions
	    WHERE media_id=$1 AND locale=$2 AND row_version=$3`, mediaID, locale, version).Scan(&changeID)
	require.NoError(t, err)

	return changeID
}

func writeMediaText(
	t *testing.T, connection *pgx.Conn, mediaID, locale string, version int, alt string, restore *string,
) error {
	t.Helper()

	ctx := t.Context()
	transaction, err := connection.Begin(ctx)
	require.NoError(t, err)

	defer rollbackProvisionWriter(t, transaction)

	const snapshot = `WITH change AS (
	    INSERT INTO public.metadata_changes (id,actor_id,subject_kind,action,origin,command_id,restored_from_change_id)
	    VALUES (uuidv7(),$1,4,CASE WHEN $2::uuid IS NULL THEN 2 ELSE 3 END,1,uuidv7(),$2)
	    RETURNING id
	)
	INSERT INTO public.media_translation_revisions (id,media_id,locale,row_version,change_id,alt_text,description,caption)
	SELECT $3::uuid,$4::uuid,$5::text,$6::bigint,id,$7::text,$8::text,'' FROM change`

	var revision string

	err = transaction.QueryRow(ctx, "SELECT uuidv7()::text").Scan(&revision)
	require.NoError(t, err)

	statement := `INSERT INTO public.media_translations
	    (media_id,locale,row_version,current_revision_id,alt_text,origin,description,caption)
	    VALUES ($1,$2,$3,$4,$5,1,$6,'')`
	if version > 1 {
		statement = `UPDATE public.media_translations
		    SET row_version=$3,current_revision_id=$4,alt_text=$5,description=$6
		    WHERE media_id=$1 AND locale=$2`
	}

	_, err = transaction.Exec(ctx, statement, mediaID, locale, version, revision, alt, fixtureMediaDescription)
	if err != nil {
		return fmt.Errorf("write media head: %w", err)
	}

	_, err = transaction.Exec(ctx, snapshot,
		acceptanceActorID, restore, revision, mediaID, locale, version, alt, fixtureMediaDescription)
	if err != nil {
		return fmt.Errorf("insert media snapshot: %w", err)
	}

	err = transaction.Commit(ctx)
	if err != nil {
		return fmt.Errorf("commit media text: %w", err)
	}

	return nil
}

func TestMediaHistoryUpgradesRegisteredMedia(t *testing.T) {
	t.Parallel()

	fixture := newAcceptanceDatabaseFixtureAt(t, acceptanceBeforeMediaTranslation)
	owner := fixture.connection
	requireAuthorFixtureSchema(t, owner, "20261113003000")

	mediaID := seedMediaTextSubject(t, owner)
	applyAcceptanceMigrations(t, fixture.address, acceptanceNextMigration)
	requireAuthorFixtureSchema(t, owner, "20261113003100")
	appendMediaText(t, owner, mediaID, schemaAuthorUkrainian, 1, fixtureMediaAlt, nil)

	var objectKey string

	err := owner.QueryRow(t.Context(), `SELECT blob.object_key FROM public.media AS medium
	    JOIN public.media_blobs AS blob ON blob.id = medium.blob_id WHERE medium.id=$1`, mediaID).Scan(&objectKey)
	require.NoError(t, err)
	require.Equal(t, "blobs/sha256/"+mediaDigest+"/42", objectKey)
}
