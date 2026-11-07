//go:build integration

package postgres_test

import (
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/application"
)

func TestExternalLinkSchemaEnforcesExactLongTargets(t *testing.T) {
	t.Parallel()

	database := newAcceptanceDatabaseFixture(t)
	_, err := database.connection.Exec(t.Context(), userFixtureSQL)
	require.NoError(t, err)

	const root = "https://example.com/"

	target := root + strings.Repeat("long-target-", 8000)
	link, err := insertExternalLinkSchema(t.Context(), database.connection, target)
	require.NoError(t, err)
	_, err = insertExternalLinkSchema(t.Context(), database.connection, target)
	requireJobSQLState(t, err, "23505")
	_, err = insertExternalLinkSchema(t.Context(), database.connection, target+"other")
	require.NoError(t, err)
	_, err = insertExternalLinkSchema(t.Context(), database.connection, "https://EXAMPLE.com/")
	requireJobSQLState(t, err, "23514")

	var noSource pgtype.UUID

	_, err = writeExternalLinkShared(t.Context(), database.connection, externalLinkSharedInput{
		linkID: link.linkID, source: noSource, target: target,
		action: application.MetadataDelete, retired: true,
	})
	require.NoError(t, err)
	_, err = insertExternalLinkSchema(t.Context(), database.connection, target)
	requireJobSQLState(t, err, "23505")

	var stored string

	err = database.connection.QueryRow(t.Context(),
		"SELECT target_url::text FROM public.external_link_revisions WHERE id = $1", link.revisionID).Scan(&stored)
	require.NoError(t, err)
	assert.Equal(t, target, stored)
}

func TestExternalLinkSchemaRequiresImmutableMatchingSharedHeads(t *testing.T) {
	t.Parallel()

	database := newAcceptanceDatabaseFixture(t)
	_, err := database.connection.Exec(t.Context(), userFixtureSQL)
	require.NoError(t, err)
	link, err := insertExternalLinkSchema(t.Context(), database.connection, "https://example.com/initial")
	require.NoError(t, err)

	_, err = database.connection.Exec(t.Context(),
		"UPDATE public.external_links SET target_url = 'https://example.com/changed' WHERE id = $1", link.linkID)
	requireJobSQLState(t, err, "23514")
	_, err = database.connection.Exec(t.Context(),
		"UPDATE public.external_link_revisions SET target_url = 'https://example.com/changed' WHERE id = $1",
		link.revisionID)
	requireJobSQLState(t, err, "23514")
	_, err = database.connection.Exec(t.Context(), "DELETE FROM public.external_link_revisions WHERE id = $1",
		link.revisionID)
	requireJobSQLState(t, err, "23514")
	_, err = database.connection.Exec(t.Context(), "TRUNCATE public.external_link_revisions CASCADE")
	requireJobSQLState(t, err, "23514")
}

func TestExternalLinkSchemaRejectsDuplicatesWithinOneStatementAndKeepsLockRegistry(t *testing.T) {
	t.Parallel()

	database := newAcceptanceDatabaseFixture(t)
	_, err := database.connection.Exec(t.Context(), `INSERT INTO public.external_links
        (id, target_url, row_version, current_revision_id)
        SELECT uuidv7(), 'https://example.com/batch', 1, uuidv7() FROM generate_series(1, 2)`)
	requireJobSQLState(t, err, "23505")

	for _, statement := range []string{
		"DELETE FROM public.external_link_url_locks WHERE bucket_id = 0",
		"UPDATE public.external_link_url_locks SET bucket_id = 1 WHERE bucket_id = 0",
		"TRUNCATE public.external_link_url_locks",
		"INSERT INTO public.external_link_url_locks VALUES (256)",
	} {
		_, err = database.connection.Exec(t.Context(), statement)
		requireJobSQLState(t, err, "23514")
	}

	const buckets = 256

	var count int

	err = database.connection.QueryRow(t.Context(), "SELECT count(*) FROM public.external_link_url_locks").Scan(&count)
	require.NoError(t, err)
	assert.Equal(t, buckets, count)
}

func TestExternalLinkSharedSchemaUpgradesExistingMetadata(t *testing.T) {
	t.Parallel()

	database := newAcceptanceDatabaseFixtureAt(t, acceptanceBeforeTagWrite)
	applyAcceptanceMigrations(t, database.address, acceptanceNextMigration)
	applyAcceptanceMigrations(t, database.address, acceptanceNextMigration)
	requireAuthorFixtureSchema(t, database.connection, "20261107000200")
	initial := authorCreateSQLParams(t)
	require.NoError(t, commitAuthorSchemaReceipt(t, database, initial, authorReceiptComplete))

	var before, after string

	query := "SELECT row_to_json(author)::text FROM public.authors AS author WHERE id = $1"
	require.NoError(t, database.connection.QueryRow(t.Context(), query, initial.AuthorID).Scan(&before))
	applyAcceptanceMigrations(t, database.address, acceptanceNextMigration)
	requireAuthorFixtureSchema(t, database.connection, "20261107000300")
	require.NoError(t, database.connection.QueryRow(t.Context(), query, initial.AuthorID).Scan(&after))
	assert.JSONEq(t, before, after)

	_, err := insertExternalLinkSchema(t.Context(), database.connection, "https://example.com/after-upgrade")
	require.NoError(t, err)
}
