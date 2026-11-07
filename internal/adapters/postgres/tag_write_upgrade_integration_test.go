//go:build integration

package postgres_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

func TestTagWriteAcceptanceUpgradesExistingReceipts(t *testing.T) {
	t.Parallel()

	database := newAcceptanceDatabaseFixtureAt(t, acceptanceBeforeTagWrite)
	requireAuthorFixtureSchema(t, database.connection, "20261106001400")
	initial := authorCreateSQLParams(t)
	require.NoError(t, commitAuthorSchemaReceipt(t, database, initial, authorReceiptComplete))
	transaction, err := database.connection.Begin(t.Context())
	require.NoError(t, err)

	defer rollbackProvisionWriter(t, transaction)

	writeTagCreationFixture(t, transaction, tagCreationScenario{
		name: "before tag writes", audit: true, search: true, enabled: true,
	})
	require.NoError(t, transaction.Commit(t.Context()))

	var tag tagSchemaFixture

	require.NoError(t, database.connection.QueryRow(t.Context(), `SELECT tag.id, tag.current_revision_id,
        localized.current_revision_id, revision.change_id FROM public.tags AS tag
        JOIN public.tag_translations AS localized ON localized.tag_id = tag.id AND localized.locale = 'uk-UA'
        JOIN public.tag_revisions AS revision ON revision.id = tag.current_revision_id
        WHERE tag.identifier = 'fixture_tag'`).Scan(&tag.tagID, &tag.globalID, &tag.localID, &tag.changeID))

	applyAcceptanceMigrations(t, database.address, acceptanceNextMigration)
	requireAuthorFixtureSchema(t, database.connection, "20261107000100")

	receipt, err := sqlgen.New(database.connection).ReadAuthorCreationReceipt(t.Context(),
		sqlgen.ReadAuthorCreationReceiptParams{ActorID: initial.ActorID, CommandID: initial.CommandID})
	require.NoError(t, err)
	require.Equal(t, initial.AuthorID, receipt.ResultAuthorID)

	var unchanged bool

	require.NoError(t, database.connection.QueryRow(t.Context(), `SELECT tag_write_unchanged
        FROM public.idempotency_keys WHERE operation_code = 7 AND result_tag_id = $1`,
		tag.tagID).Scan(&unchanged))
	require.False(t, unchanged)
	transaction, err = database.connection.Begin(t.Context())
	require.NoError(t, err)

	defer rollbackProvisionWriter(t, transaction)

	writeTagAcceptanceFixture(t, transaction, tag, tagWriteScenario{
		name: "after upgrade", locale: locale.Ukrainian, action: 2, add: false, unchanged: false,
		audit: true, search: true, accepted: true,
	})
	require.NoError(t, transaction.Commit(t.Context()))
}

func TestTagWriteAcceptanceDisabledLocaleHasNoProjection(t *testing.T) {
	t.Parallel()

	database := newAcceptanceDatabaseFixture(t)
	_, err := database.connection.Exec(t.Context(), userFixtureSQL)
	require.NoError(t, err)
	tag, err := insertTagSchemaFixture(t, database, "disabled_tag", "Назва", string(locale.Ukrainian))
	require.NoError(t, err)
	_, err = database.connection.Exec(t.Context(), "UPDATE public.locales SET enabled = false WHERE code = 'uk-UA'")
	require.NoError(t, err)
	transaction, err := database.connection.Begin(t.Context())
	require.NoError(t, err)

	defer rollbackProvisionWriter(t, transaction)

	writeTagAcceptanceFixture(t, transaction, tag, tagWriteScenario{
		name: "disabled locale", locale: locale.Ukrainian, action: 2, add: false, unchanged: false,
		audit: true, search: false, accepted: true,
	})
	require.NoError(t, transaction.Commit(t.Context()))

	var count int64

	require.NoError(t, database.connection.QueryRow(t.Context(),
		"SELECT count(*) FROM public.search_documents WHERE tag_id = $1", tag.tagID).Scan(&count))
	require.Zero(t, count)
}
