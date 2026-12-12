//go:build integration

package postgres_test

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"
)

const deleteMediaFixtureSQL = "UPDATE public.media SET deleted_at = updated_at WHERE id = $1"

const retainAttachmentSQL = `INSERT INTO public.post_global_revisions
	(id, post_id, change_id, sequence, attachment_id, author_count, tag_count)
	SELECT uuidv7(), post_id, id, 1, $2, 0, 0 FROM public.post_changes WHERE post_id = $1 AND actor_id = $3`

const retainSEOMediaSQL = `WITH change AS (
	INSERT INTO public.post_changes (id, post_id, actor_id, command_id, origin, save_kind)
	VALUES (uuidv7(), $1, $3, gen_random_uuid(), 1, 2) RETURNING id
)
INSERT INTO public.post_translation_revisions
	(id, post_id, locale, change_id, sequence, title, content, slug, seo_media_id, reference_count)
SELECT uuidv7(), $1, 'en-US', id, 2, 'SEO title', 'SEO sample content', 'seo-revision', $2, 0 FROM change`

type retainedMediaFixture struct {
	name       string
	sql        string
	constraint string
}

func mediaReferenceFixtures() []retainedMediaFixture {
	return []retainedMediaFixture{
		{name: "attachment", sql: retainAttachmentSQL, constraint: "post_global_revisions_attachment_available_fk"},
		{name: "seo", sql: retainSEOMediaSQL, constraint: "post_translation_revisions_seo_media_available_fk"},
	}
}

func TestMediaReferenceAvailabilityGuardsCommitOrder(t *testing.T) {
	t.Parallel()

	for _, reference := range mediaReferenceFixtures() {
		t.Run(reference.name+" reference first", func(t *testing.T) {
			t.Parallel()

			assertMediaReferenceRace(t, reference, true)
		})
		t.Run(reference.name+" deletion first", func(t *testing.T) {
			t.Parallel()

			assertMediaReferenceRace(t, reference, false)
		})
	}
}

func assertMediaReferenceRace(t *testing.T, reference retainedMediaFixture, referenceFirst bool) {
	t.Helper()

	database := newAcceptanceDatabaseFixture(t)
	owner := database.connection
	mediaID := seedMediaTextSubject(t, owner)
	post := seedMediaReferencePost(t, owner)
	second := apiRoleConnection(t, database.address)
	observer := apiRoleConnection(t, database.address)

	ctx, cancel := context.WithTimeout(t.Context(), 12*time.Second)
	defer cancel()

	winner, err := owner.Begin(ctx)
	require.NoError(t, err)

	defer rollbackProvisionWriter(t, winner)

	loser, err := second.Begin(ctx)
	require.NoError(t, err)

	defer rollbackProvisionWriter(t, loser)

	referenceTx, deleteTx := loser, winner
	if referenceFirst {
		referenceTx, deleteTx = winner, loser
	}

	write := func() error { return writeMediaReference(ctx, referenceTx, reference, post, mediaID) }
	remove := func() error {
		_, err := deleteTx.Exec(ctx, deleteMediaFixtureSQL, mediaID)

		return wrapPostReferenceFixtureError(err)
	}

	first, last, expected := remove, write, "23503"
	if referenceFirst {
		first, last, expected = write, remove, "23001"
	}

	require.NoError(t, first())
	assertReferenceRaceLoser(ctx, t, winner, second, observer, last, expected, reference.constraint)
	require.NoError(t, loser.Rollback(ctx))

	var available bool

	err = observer.QueryRow(ctx, "SELECT available FROM public.media WHERE id=$1", mediaID).Scan(&available)
	require.NoError(t, err)
	require.Equal(t, referenceFirst, available)
}

func seedMediaReferencePost(t *testing.T, owner *pgx.Conn) string {
	t.Helper()

	transaction, err := owner.Begin(t.Context())
	require.NoError(t, err)

	defer rollbackProvisionWriter(t, transaction)

	id, _ := insertPostRevision(t, transaction)
	require.NoError(t, transaction.Commit(t.Context()))

	return id
}

func writeMediaReference(
	ctx context.Context, transaction pgx.Tx, reference retainedMediaFixture, postID, mediaID string,
) error {
	_, err := transaction.Exec(ctx, reference.sql, postID, mediaID, acceptanceActorID)

	return wrapPostReferenceFixtureError(err)
}

func TestMediaReferenceAvailabilityPopulatedUpgrade(t *testing.T) {
	t.Parallel()

	database := newAcceptanceDatabaseFixtureAt(t, acceptanceBeforeMediaReferences)
	owner := database.connection
	requireAuthorFixtureSchema(t, owner, "20261113003400")

	mediaID := seedMediaTextSubject(t, owner)
	post := seedMediaReferencePost(t, owner)
	retainBothMediaReferences(t, owner, post, mediaID)
	unreferenced := seedMediaWithoutPostReference(t, owner, mediaID)
	appendMediaText(t, owner, unreferenced, schemaAuthorUkrainian, 1, fixtureMediaAlt, nil)

	applyAcceptanceMigrations(t, database.address, acceptanceNextMigration)
	requireAuthorFixtureSchema(t, owner, "20261113003500")

	var attachmentID, seoID string

	ctx := t.Context()
	err := owner.QueryRow(ctx, `SELECT shared.attachment_id::text, revision.seo_media_id::text
		FROM public.post_global_revisions AS shared
		JOIN public.post_translation_revisions AS revision ON revision.post_id=shared.post_id
		WHERE shared.post_id=$1 AND revision.sequence=2`, post).Scan(&attachmentID, &seoID)
	require.NoError(t, err)
	require.Equal(t, mediaID, attachmentID)
	require.Equal(t, mediaID, seoID)

	_, err = owner.Exec(ctx, deleteMediaFixtureSQL, mediaID)
	requireJobSQLState(t, err, "23001")
	_, err = owner.Exec(ctx, deleteMediaFixtureSQL, unreferenced)
	require.NoError(t, err)
}

func retainBothMediaReferences(t *testing.T, owner *pgx.Conn, post, mediaID string) {
	t.Helper()

	ctx := t.Context()
	transaction, err := owner.Begin(ctx)
	require.NoError(t, err)

	defer rollbackProvisionWriter(t, transaction)

	for _, reference := range mediaReferenceFixtures() {
		require.NoError(t, writeMediaReference(ctx, transaction, reference, post, mediaID))
	}

	require.NoError(t, transaction.Commit(ctx))
}

func seedMediaWithoutPostReference(t *testing.T, owner *pgx.Conn, existing string) string {
	t.Helper()

	var mediaID string

	err := owner.QueryRow(t.Context(), `INSERT INTO public.media (id, blob_id, original_filename, created_by)
		SELECT uuidv7(), blob_id, 'independent.png', created_by FROM public.media WHERE id=$1
		RETURNING id::text`, existing).Scan(&mediaID)
	require.NoError(t, err)

	return mediaID
}
