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

type tagCreationScenario struct {
	name    string
	audit   bool
	search  bool
	enabled bool
}

func TestTagCreationSchemaRequiresCompleteBundle(t *testing.T) {
	t.Parallel()

	for _, scenario := range []tagCreationScenario{
		{name: "complete tag", audit: true, search: true, enabled: true},
		{name: "absent tag audit", audit: false, search: true, enabled: true},
		{name: "absent tag projection", audit: true, search: false, enabled: true},
		{name: "disabled tag locale", audit: true, search: false, enabled: false},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			t.Parallel()

			database := newAcceptanceDatabaseFixture(t)
			_, err := database.connection.Exec(t.Context(), userFixtureSQL)
			require.NoError(t, err)

			if !scenario.enabled {
				_, err = database.connection.Exec(t.Context(), "UPDATE public.locales SET enabled = false WHERE code = 'uk-UA'")
				require.NoError(t, err)
			}

			transaction, err := database.connection.Begin(t.Context())
			require.NoError(t, err)

			defer rollbackProvisionWriter(t, transaction)

			writeTagCreationFixture(t, transaction, scenario)
			err = transaction.Commit(t.Context())

			if scenario.audit && scenario.search == scenario.enabled {
				require.NoError(t, err)
			} else {
				requireJobSQLState(t, err, "23514")
			}
		})
	}
}

func TestTagCreationSchemaUpgradesExistingAuthorReceipts(t *testing.T) {
	t.Parallel()

	database := newAcceptanceDatabaseFixtureAt(t, acceptanceBeforeTagCreation)
	requireAuthorFixtureSchema(t, database.connection, "20261106001300")

	initial := authorCreateSQLParams(t)
	require.NoError(t, commitAuthorSchemaReceipt(t, database, initial, authorReceiptComplete))
	applyAcceptanceMigrations(t, database.address, acceptanceNextMigration)
	requireAuthorFixtureSchema(t, database.connection, "20261106001400")

	receipt, err := sqlgen.New(database.connection).ReadAuthorCreationReceipt(t.Context(),
		sqlgen.ReadAuthorCreationReceiptParams{ActorID: initial.ActorID, CommandID: initial.CommandID})
	require.NoError(t, err)
	require.Equal(t, initial.AuthorID, receipt.ResultAuthorID)
	require.Equal(t, initial.GlobalRevisionID, receipt.ResultAuthorGlobalRevisionID)

	transaction, err := database.connection.Begin(t.Context())
	require.NoError(t, err)

	defer rollbackProvisionWriter(t, transaction)

	writeTagCreationFixture(t, transaction, tagCreationScenario{
		name: "after upgrade", audit: true, search: true, enabled: true,
	})
	require.NoError(t, transaction.Commit(t.Context()))
}

func writeTagCreationFixture(t *testing.T, transaction pgx.Tx, scenario tagCreationScenario) {
	t.Helper()

	var actor pgtype.UUID

	require.NoError(t, actor.Scan(acceptanceActorID))

	parameters := sqlgen.CreateTagWithInitialTranslationParams{
		ChangeID: newAuthorSQLID(t), ActorID: actor, CommandID: newAuthorSQLID(t),
		TagID: newAuthorSQLID(t), Identifier: "fixture_tag", GlobalRevisionID: newAuthorSQLID(t),
		Locale: string(locale.Ukrainian), Title: "Назва", LocaleRevisionID: newAuthorSQLID(t),
	}
	queries := sqlgen.New(transaction)
	err := queries.ClaimTagCreation(t.Context(), sqlgen.ClaimTagCreationParams{
		ActorID: actor, CommandID: parameters.CommandID, RequestHash: make([]byte, 32),
	})
	require.NoError(t, err)
	created, err := queries.CreateTagWithInitialTranslation(t.Context(), parameters)
	require.NoError(t, err)

	if scenario.search {
		_, err = queries.RefreshTagSearchDocuments(t.Context(), sqlgen.RefreshTagSearchDocumentsParams{
			TagID: created.TagID, Locale: pgtype.Text{String: parameters.Locale, Valid: true},
		})
		require.NoError(t, err)
	}

	if scenario.audit {
		err = queries.InsertTagCreationAudit(t.Context(), sqlgen.InsertTagCreationAuditParams{
			AuditID: newAuthorSQLID(t), ActorID: actor, TagID: created.TagID,
			CommandID: parameters.CommandID, RequestID: "tag-creation-acceptance",
		})
		require.NoError(t, err)
	}

	updated, err := queries.CompleteTagCreation(t.Context(), sqlgen.CompleteTagCreationParams{
		ActorID: actor, CommandID: parameters.CommandID, TagID: created.TagID,
		GlobalRevisionID: created.GlobalRevisionID, LocaleRevisionID: created.LocaleRevisionID,
	})
	require.NoError(t, err)
	require.EqualValues(t, 1, updated)
}
