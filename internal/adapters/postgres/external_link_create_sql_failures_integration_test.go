//go:build integration

package postgres_test

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

const externalLinkSQLTarget = "https://example.com/sql-create"

func TestExternalLinkCreateSQLRollsBackInvalidInputs(t *testing.T) {
	t.Parallel()

	for _, scenario := range []struct{ name, target, code, title, state string }{
		{name: "unregistered SQL locale", target: externalLinkSQLTarget, code: "xx-XX",
			title: externalLinkSQLTitle, state: "23503"},
		{name: "non HTTPS SQL target", target: "http://example.com/rejected", code: string(locale.Ukrainian),
			title: externalLinkSQLTitle, state: "23514"},
		{name: "noncanonical SQL target", target: "HTTPS://EXAMPLE.COM", code: string(locale.Ukrainian),
			title: externalLinkSQLTitle, state: "23514"},
		{name: "blank SQL title", target: externalLinkSQLTarget, code: string(locale.Ukrainian),
			title: " \t\n\u00a0", state: "23514"},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			t.Parallel()

			database := newAcceptanceDatabaseFixture(t)
			_, err := database.connection.Exec(t.Context(), userFixtureSQL)
			require.NoError(t, err)
			transaction, err := database.connection.Begin(t.Context())
			require.NoError(t, err)

			defer rollbackProvisionWriter(t, transaction)

			params := externalLinkCreateSQLParams(t, externalLinkSQLTarget)
			hash := externalLinkSQLFingerprint(t, params)
			params.TargetUrl, params.Locale, params.Title = scenario.target, scenario.code, scenario.title
			queries := sqlgen.New(transaction)
			err = queries.ClaimExternalLinkCreation(t.Context(), sqlgen.ClaimExternalLinkCreationParams{
				ActorID: params.ActorID, CommandID: params.CommandID, RequestHash: hash[:],
			})
			require.NoError(t, err)
			_, err = queries.CreateExternalLinkWithInitialTranslation(t.Context(), params)
			requireJobSQLState(t, err, scenario.state)
			require.NoError(t, transaction.Rollback(t.Context()))
			requireExternalLinkAcceptanceRows(t, database, 0)
		})
	}
}

func TestExternalLinkCreateSQLRollsBackDuplicateTarget(t *testing.T) {
	t.Parallel()

	database := newAcceptanceDatabaseFixture(t)
	_, err := database.connection.Exec(t.Context(), userFixtureSQL)
	require.NoError(t, err)
	transaction, err := database.connection.Begin(t.Context())
	require.NoError(t, err)

	defer rollbackProvisionWriter(t, transaction)

	writeExternalLinkSQLBundle(t, transaction, externalLinkCreateSQLParams(t, externalLinkSQLTarget), true)
	require.NoError(t, transaction.Commit(t.Context()))
	transaction, err = database.connection.Begin(t.Context())
	require.NoError(t, err)

	defer rollbackProvisionWriter(t, transaction)

	params := externalLinkCreateSQLParams(t, externalLinkSQLTarget)
	hash := externalLinkSQLFingerprint(t, params)
	queries := sqlgen.New(transaction)
	err = queries.ClaimExternalLinkCreation(t.Context(), sqlgen.ClaimExternalLinkCreationParams{
		ActorID: params.ActorID, CommandID: params.CommandID, RequestHash: hash[:],
	})
	require.NoError(t, err)
	_, err = queries.CreateExternalLinkWithInitialTranslation(t.Context(), params)
	requireJobSQLState(t, err, "23505")

	failure, ok := errors.AsType[*pgconn.PgError](err)
	require.True(t, ok)
	assert.Equal(t, "external_links_target_url_key", failure.ConstraintName)
	require.NoError(t, transaction.Rollback(t.Context()))
	requireExternalLinkAcceptanceRows(t, database, 7)
}
