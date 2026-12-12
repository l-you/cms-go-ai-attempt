//go:build integration

package postgres_test

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/application"
)

const publishExternalReferenceSQL = `UPDATE public.post_translations SET published_revision_id = draft_revision_id
	WHERE post_id = $1`

func TestExternalLinkPublicationReference(t *testing.T) {
	t.Parallel()

	fixture := authorCreationStoreFixture(t)
	ctx := t.Context()
	owner := fixture.database.connection
	transaction, err := owner.Begin(ctx)
	require.NoError(t, err)

	defer func() { _ = transaction.Rollback(context.WithoutCancel(ctx)) }()

	postID, retire := insertExternalPublicationDraft(t, transaction)
	require.NoError(t, transaction.Commit(ctx))

	_, err = fixture.connection.Exec(ctx, publishExternalReferenceSQL, postID)
	require.NoError(t, err)
	_, err = fixture.connection.Exec(ctx, "DELETE FROM public.published_post_external_links WHERE post_id = $1", postID)
	requireJobSQLState(t, err, "42501")

	_, err = writeExternalLinkShared(ctx, owner, retire)
	requireJobSQLState(t, err, "23001")

	_, err = owner.Exec(ctx, "UPDATE public.post_translations SET published_revision_id = NULL WHERE post_id = $1", postID)
	require.NoError(t, err)
	archived, err := writeExternalLinkShared(ctx, owner, retire)
	require.NoError(t, err)

	_, err = owner.Exec(ctx, publishExternalReferenceSQL, postID)
	requireJobSQLState(t, err, "23503")
	assertExternalLinkArchivedRestore(ctx, t, owner, postID, retire, archived.changeID)
}

func TestExternalLinkPublicationReferenceRace(t *testing.T) {
	t.Parallel()

	t.Run("publication commits first", func(t *testing.T) {
		t.Parallel()

		assertExternalLinkPublicationRace(t, true)
	})
	t.Run("retirement commits first", func(t *testing.T) {
		t.Parallel()

		assertExternalLinkPublicationRace(t, false)
	})
}

func assertExternalLinkPublicationRace(t *testing.T, publishFirst bool) {
	t.Helper()

	fixture := newPostRevisionFixture(t)
	postID, retire := insertExternalPublicationDraft(t, fixture.transaction)

	ctx, cancel := context.WithTimeout(t.Context(), 12*time.Second)
	defer cancel()

	require.NoError(t, fixture.transaction.Commit(ctx))

	second := apiRoleConnection(t, fixture.database.address)
	observer := apiRoleConnection(t, fixture.database.address)
	winner, err := fixture.database.connection.Begin(ctx)
	require.NoError(t, err)

	defer func() { _ = winner.Rollback(context.WithoutCancel(ctx)) }()

	loser, err := second.Begin(ctx)
	require.NoError(t, err)

	defer func() { _ = loser.Rollback(context.WithoutCancel(ctx)) }()

	first := func() error { return publishExternalReference(ctx, winner, postID) }
	last := func() error {
		_, writeErr := writeExternalLinkShared(ctx, loser, retire)

		return writeErr
	}
	expected := "23001"

	if !publishFirst {
		first = func() error {
			_, writeErr := writeExternalLinkShared(ctx, winner, retire)

			return writeErr
		}
		last = func() error { return publishExternalReference(ctx, loser, postID) }
		expected = "23503"
	}

	require.NoError(t, first())
	assertReferenceRaceLoser(ctx, t, winner, second, observer, last, expected,
		"published_post_external_links_live_target_fk")
}

func insertExternalPublicationDraft(t *testing.T, transaction pgx.Tx) (string, externalLinkSharedInput) {
	t.Helper()

	ctx := t.Context()
	postID, revisionID := insertPostRevisionWithReferences(t, transaction, 1)
	link, err := insertExternalLinkSchema(ctx, transaction, externalLinkSQLTarget)
	require.NoError(t, err)

	_, err = transaction.Exec(ctx, `INSERT INTO public.translation_revision_links
		(revision_id, position, reference_count, external_link_id) VALUES ($1, 0, 1, $2)`, revisionID, link.linkID)
	require.NoError(t, err)

	var noSource pgtype.UUID

	return postID, externalLinkSharedInput{linkID: link.linkID, source: noSource, target: externalLinkSQLTarget,
		action: application.MetadataDelete, retired: true}
}

func publishExternalReference(ctx context.Context, writer pgx.Tx, postID string) error {
	_, err := writer.Exec(ctx, publishExternalReferenceSQL, postID)

	return wrapPostReferenceFixtureError(err)
}

func TestExternalLinkPublicationReferencePopulatedUpgrade(t *testing.T) {
	t.Parallel()

	database := newAcceptanceDatabaseFixtureAt(t, acceptanceBeforePublishedLinkReferences)
	owner := database.connection
	requireAuthorFixtureSchema(t, owner, "20261113002500")

	ctx := t.Context()
	transaction, err := owner.Begin(ctx)
	require.NoError(t, err)

	defer func() { _ = transaction.Rollback(context.WithoutCancel(ctx)) }()

	_, err = transaction.Exec(ctx, userFixtureSQL)
	require.NoError(t, err)

	postID, retire := insertExternalPublicationDraft(t, transaction)
	require.NoError(t, publishExternalReference(ctx, transaction, postID))
	require.NoError(t, transaction.Commit(ctx))

	applyAcceptanceMigrations(t, database.address, acceptanceNextMigration)
	requireAuthorFixtureSchema(t, owner, "20261113002600")

	_, err = writeExternalLinkShared(ctx, owner, retire)
	requireJobSQLState(t, err, "23001")
}

func assertExternalLinkArchivedRestore(
	ctx context.Context, t *testing.T, owner *pgx.Conn, postID string,
	restore externalLinkSharedInput, archived pgtype.UUID,
) {
	t.Helper()

	var initial pgtype.UUID

	err := owner.QueryRow(ctx, `SELECT change_id FROM public.external_link_revisions
		WHERE external_link_id = $1 AND row_version = 1`, restore.linkID).Scan(&initial)
	require.NoError(t, err)

	restore.source, restore.action, restore.retired = initial, application.MetadataRestore, false
	_, err = writeExternalLinkShared(ctx, owner, restore)
	require.NoError(t, err)
	_, err = owner.Exec(ctx, publishExternalReferenceSQL, postID)
	require.NoError(t, err)

	restore.source, restore.retired = archived, true
	_, err = writeExternalLinkShared(ctx, owner, restore)
	requireJobSQLState(t, err, "23001")
}
