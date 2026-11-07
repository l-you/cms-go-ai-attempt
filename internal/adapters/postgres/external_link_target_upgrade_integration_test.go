//go:build integration

package postgres_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestExternalLinkTargetDomainUpgradesExistingMetadata(t *testing.T) {
	t.Parallel()

	database := newAcceptanceDatabaseFixtureAt(t, acceptanceBeforeTagWrite)
	applyAcceptanceMigrations(t, database.address, acceptanceNextMigration)
	requireAuthorFixtureSchema(t, database.connection, "20261107000100")
	initial := authorCreateSQLParams(t)
	require.NoError(t, commitAuthorSchemaReceipt(t, database, initial, authorReceiptComplete))

	var before, after string

	query := "SELECT row_to_json(author)::text FROM public.authors AS author WHERE id = $1"
	require.NoError(t, database.connection.QueryRow(t.Context(), query, initial.AuthorID).Scan(&before))

	applyAcceptanceMigrations(t, database.address, acceptanceNextMigration)
	requireAuthorFixtureSchema(t, database.connection, "20261107000200")
	require.NoError(t, database.connection.QueryRow(t.Context(), query, initial.AuthorID).Scan(&after))
	assert.JSONEq(t, before, after)

	var target string

	err := database.connection.QueryRow(t.Context(), "SELECT 'https://example.com/'::public.https_target::text").
		Scan(&target)
	require.NoError(t, err)
	assert.Equal(t, "https://example.com/", target)
}
