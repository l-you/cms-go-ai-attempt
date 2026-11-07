//go:build integration

package postgres_test

import (
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
)

func TestExternalLinkCreateSQLCommitsExactLongTargetAndCoreFingerprint(t *testing.T) {
	t.Parallel()

	database := newAcceptanceDatabaseFixture(t)
	_, err := database.connection.Exec(t.Context(), userFixtureSQL)
	require.NoError(t, err)
	transaction, err := database.connection.Begin(t.Context())
	require.NoError(t, err)

	defer rollbackProvisionWriter(t, transaction)

	target := "https://example.com/" + strings.Repeat("a", 96000)
	params := externalLinkCreateSQLParams(t, target)
	created := writeExternalLinkSQLBundle(t, transaction, params, true)
	require.NoError(t, transaction.Commit(t.Context()))
	assert.Equal(t, params.ExternalLinkID, created.ExternalLinkID)
	assert.Equal(t, params.GlobalRevisionID, created.GlobalRevisionID)
	assert.Equal(t, params.LocaleRevisionID, created.LocaleRevisionID)

	queries := sqlgen.New(database.connection)
	receipt, err := queries.ReadExternalLinkCreationReceipt(t.Context(), sqlgen.ReadExternalLinkCreationReceiptParams{
		ActorID: params.ActorID, CommandID: params.CommandID,
	})
	require.NoError(t, err)
	hash := externalLinkSQLFingerprint(t, params)
	assert.Equal(t, hash[:], receipt.RequestHash)
	assert.Equal(t, created.ExternalLinkID, receipt.ResultExternalLinkID)
	assert.Equal(t, created.GlobalRevisionID, receipt.ResultExternalLinkGlobalRevisionID)
	assert.Equal(t, created.LocaleRevisionID, receipt.ResultExternalLinkLocaleRevisionID)

	var storedTarget, title, code string

	err = database.connection.QueryRow(t.Context(), `SELECT link.target_url::text, title.title, title.locale
        FROM public.external_links AS link JOIN public.external_link_translations AS title
            ON title.external_link_id = link.id
        WHERE link.id = $1 AND link.current_revision_id = $2 AND title.current_revision_id = $3`,
		created.ExternalLinkID, created.GlobalRevisionID, created.LocaleRevisionID).Scan(&storedTarget, &title, &code)
	require.NoError(t, err)
	assert.Equal(t, target, storedTarget)
	assert.Equal(t, params.Title, title)
	assert.Equal(t, params.Locale, code)
	requireExternalLinkAcceptanceRows(t, database, 7)

	for _, lookup := range []sqlgen.ReadExternalLinkCreationReceiptParams{
		{ActorID: newAuthorSQLID(t), CommandID: params.CommandID},
		{ActorID: params.ActorID, CommandID: newAuthorSQLID(t)},
	} {
		_, err = queries.ReadExternalLinkCreationReceipt(t.Context(), lookup)
		require.ErrorIs(t, err, pgx.ErrNoRows)
	}

	err = queries.ClaimExternalLinkCreation(t.Context(), sqlgen.ClaimExternalLinkCreationParams{
		ActorID: params.ActorID, CommandID: params.CommandID, RequestHash: hash[:],
	})
	requireJobSQLState(t, err, "23505")
	requireExternalLinkAcceptanceRows(t, database, 7)
}

func TestExternalLinkCreateSQLRollsBackWithoutAudit(t *testing.T) {
	t.Parallel()

	database := newAcceptanceDatabaseFixture(t)
	_, err := database.connection.Exec(t.Context(), userFixtureSQL)
	require.NoError(t, err)
	transaction, err := database.connection.Begin(t.Context())
	require.NoError(t, err)

	defer rollbackProvisionWriter(t, transaction)

	writeExternalLinkSQLBundle(t, transaction, externalLinkCreateSQLParams(t, "https://example.com/no-audit"), false)
	err = transaction.Commit(t.Context())
	requireJobSQLState(t, err, "23514")
	requireExternalLinkAcceptanceRows(t, database, 0)
}
