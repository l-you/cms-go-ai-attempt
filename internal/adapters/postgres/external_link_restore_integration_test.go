//go:build integration

package postgres_test

import (
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/application"
)

const externalLinkRestoreTarget = "https://example.com/original"

func TestExternalLinkSharedRestoreRechecksScopeFieldsAndUniqueness(t *testing.T) {
	t.Parallel()

	database := newAcceptanceDatabaseFixture(t)
	_, err := database.connection.Exec(t.Context(), userFixtureSQL)
	require.NoError(t, err)
	first, err := insertExternalLinkSchema(t.Context(), database.connection, externalLinkRestoreTarget)
	require.NoError(t, err)
	other, err := insertExternalLinkSchema(t.Context(), database.connection, "https://example.com/other")
	require.NoError(t, err)

	var absent pgtype.UUID

	input := externalLinkSharedInput{
		linkID: first.linkID, source: absent, target: "https://example.com/edited",
		action: application.MetadataUpdate, retired: false,
	}
	_, err = writeExternalLinkShared(t.Context(), database.connection, input)
	require.NoError(t, err)

	input.source, input.action, input.target = other.changeID, application.MetadataRestore, externalLinkRestoreTarget
	_, err = writeExternalLinkShared(t.Context(), database.connection, input)
	requireJobSQLState(t, err, "23514")

	input.source, input.target = first.changeID, "https://example.com/wrong"
	_, err = writeExternalLinkShared(t.Context(), database.connection, input)
	requireJobSQLState(t, err, "23514")

	input.target = externalLinkRestoreTarget
	restored, err := writeExternalLinkShared(t.Context(), database.connection, input)
	require.NoError(t, err)
	require.NotEqual(t, first.revisionID, restored.revisionID)
	require.Equal(t, first.linkID, restored.linkID)

	input.source, input.action, input.target = absent, application.MetadataUpdate, "https://example.com/moved"
	_, err = writeExternalLinkShared(t.Context(), database.connection, input)
	require.NoError(t, err)
	_, err = writeExternalLinkShared(t.Context(), database.connection, externalLinkSharedInput{
		linkID: other.linkID, source: absent, target: externalLinkRestoreTarget,
		action: application.MetadataUpdate, retired: false,
	})
	require.NoError(t, err)

	input.source, input.action, input.target = first.changeID, application.MetadataRestore, externalLinkRestoreTarget
	_, err = writeExternalLinkShared(t.Context(), database.connection, input)
	requireJobSQLState(t, err, "23505")
}

func TestExternalLinkSharedRestoreCannotReferenceAFutureVersion(t *testing.T) {
	t.Parallel()

	database := newAcceptanceDatabaseFixture(t)
	_, err := database.connection.Exec(t.Context(), userFixtureSQL)
	require.NoError(t, err)
	link, err := insertExternalLinkSchema(t.Context(), database.connection, "https://example.com/initial")
	require.NoError(t, err)
	transaction, err := database.connection.Begin(t.Context())
	require.NoError(t, err)

	defer rollbackProvisionWriter(t, transaction)

	var future pgtype.UUID

	err = transaction.QueryRow(t.Context(), `INSERT INTO public.metadata_changes
        (id, actor_id, subject_kind, action, origin, command_id)
        VALUES (uuidv7(), $1, 3, 2, 1, gen_random_uuid()) RETURNING id`, acceptanceActorID).Scan(&future)
	require.NoError(t, err)
	_, err = writeExternalLinkShared(t.Context(), transaction, externalLinkSharedInput{
		linkID: link.linkID, source: future, target: "https://example.com/future",
		action: application.MetadataRestore, retired: false,
	})
	require.NoError(t, err)
	_, err = transaction.Exec(t.Context(), `WITH head AS (
        UPDATE public.external_links SET row_version = row_version + 1, current_revision_id = uuidv7()
        WHERE id = $1 RETURNING id, current_revision_id, row_version, target_url
    ) INSERT INTO public.external_link_revisions (id, external_link_id, row_version, change_id, target_url)
    SELECT current_revision_id, id, row_version, $2, target_url FROM head`, link.linkID, future)
	require.NoError(t, err)
	_, err = transaction.Exec(t.Context(), "SET CONSTRAINTS ALL IMMEDIATE")
	requireJobSQLState(t, err, "23514")
	require.NoError(t, transaction.Rollback(t.Context()))

	var version int64

	err = database.connection.QueryRow(t.Context(), "SELECT row_version FROM public.external_links WHERE id = $1",
		link.linkID).Scan(&version)
	require.NoError(t, err)
	require.EqualValues(t, 1, version)
}

func TestExternalLinkSharedRestoreRejectsForeignIdenticalHistoricalTarget(t *testing.T) {
	t.Parallel()

	database := newAcceptanceDatabaseFixture(t)
	_, err := database.connection.Exec(t.Context(), userFixtureSQL)
	require.NoError(t, err)
	first, err := insertExternalLinkSchema(t.Context(), database.connection, externalLinkRestoreTarget)
	require.NoError(t, err)

	var absent pgtype.UUID

	input := externalLinkSharedInput{
		linkID: first.linkID, source: absent, target: "https://example.com/first-moved",
		action: application.MetadataUpdate, retired: false,
	}
	_, err = writeExternalLinkShared(t.Context(), database.connection, input)
	require.NoError(t, err)
	foreign, err := insertExternalLinkSchema(t.Context(), database.connection, externalLinkRestoreTarget)
	require.NoError(t, err)

	input.linkID, input.target = foreign.linkID, "https://example.com/foreign-moved"
	_, err = writeExternalLinkShared(t.Context(), database.connection, input)
	require.NoError(t, err)

	input.linkID, input.target = first.linkID, externalLinkRestoreTarget
	input.source, input.action = foreign.changeID, application.MetadataRestore
	_, err = writeExternalLinkShared(t.Context(), database.connection, input)
	requireJobSQLState(t, err, "23514")

	input.source = first.changeID
	_, err = writeExternalLinkShared(t.Context(), database.connection, input)
	require.NoError(t, err)
}

func TestExternalLinkSharedRestorePreservesSelectedRetirementState(t *testing.T) {
	t.Parallel()

	database := newAcceptanceDatabaseFixture(t)
	_, err := database.connection.Exec(t.Context(), userFixtureSQL)
	require.NoError(t, err)
	initial, err := insertExternalLinkSchema(t.Context(), database.connection, "https://example.com/retained")
	require.NoError(t, err)

	var absent pgtype.UUID

	input := externalLinkSharedInput{
		linkID: initial.linkID, source: absent, target: "https://example.com/retained",
		action: application.MetadataDelete, retired: true,
	}
	retired, err := writeExternalLinkShared(t.Context(), database.connection, input)
	require.NoError(t, err)

	input.source, input.action, input.retired = retired.changeID, application.MetadataRestore, false
	_, err = writeExternalLinkShared(t.Context(), database.connection, input)
	requireJobSQLState(t, err, "23514")

	input.source = initial.changeID
	_, err = writeExternalLinkShared(t.Context(), database.connection, input)
	require.NoError(t, err)

	input.retired = true
	_, err = writeExternalLinkShared(t.Context(), database.connection, input)
	requireJobSQLState(t, err, "23514")

	input.source = retired.changeID
	_, err = writeExternalLinkShared(t.Context(), database.connection, input)
	require.NoError(t, err)
}
