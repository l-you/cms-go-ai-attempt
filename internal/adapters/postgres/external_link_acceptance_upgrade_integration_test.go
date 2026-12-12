//go:build integration

package postgres_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/identity"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

const (
	linkUpgradeProvision = "provision ledger"
	linkUpgradeDisable   = "disable ledger"
	linkUpgradeRole      = "role ledger"
	linkUpgradeMetadata  = "metadata ledger"
)

const retainedExternalLinkAcceptanceSQL = `SELECT jsonb_build_object(
    'receipts', (SELECT jsonb_agg(to_jsonb(receipt) - 'result_external_link_id'
        - 'result_external_link_global_revision_id' - 'result_external_link_locale_revision_id'
        ORDER BY operation_code, command_id) FROM public.idempotency_keys AS receipt),
    'audits', (SELECT jsonb_agg(to_jsonb(audit) - 'target_external_link_id' ORDER BY id)
        FROM public.audit_events AS audit),
    'links', (SELECT jsonb_agg(to_jsonb(link) ORDER BY id) FROM public.external_links AS link),
    'titles', (SELECT jsonb_agg(to_jsonb(title) ORDER BY external_link_id, locale)
        FROM public.external_link_translations AS title),
    'sharedHistory', (SELECT jsonb_agg(to_jsonb(revision) ORDER BY id)
        FROM public.external_link_revisions AS revision),
    'localeHistory', (SELECT jsonb_agg(to_jsonb(revision) ORDER BY id)
        FROM public.external_link_translation_revisions AS revision)
)::text`

func TestExternalLinkCreationSchemaUpgradesAllExistingOperationShapes(t *testing.T) {
	t.Parallel()

	for _, group := range []string{linkUpgradeProvision, linkUpgradeDisable, linkUpgradeRole, linkUpgradeMetadata} {
		t.Run(group, func(t *testing.T) {
			t.Parallel()

			database := newAcceptanceDatabaseFixtureAt(t, acceptanceBeforeTagWrite)

			const stepsToLinkTitles = 4

			for range stepsToLinkTitles {
				applyAcceptanceMigrations(t, database.address, acceptanceNextMigration)
			}

			requireAuthorFixtureSchema(t, database.connection, "20261107000400")
			seedExternalLinkUpgradeLedger(t, database, group)
			shared, err := insertExternalLinkSchema(t.Context(), database.connection, "https://example.com/retained-upgrade")
			require.NoError(t, err)
			_, err = insertExternalLinkLocale(t.Context(), database.connection, shared, locale.Ukrainian, "Збережена назва")
			require.NoError(t, err)

			var before, after string

			require.NoError(t, database.connection.QueryRow(t.Context(), retainedExternalLinkAcceptanceSQL).Scan(&before))
			applyAcceptanceMigrations(t, database.address, acceptanceNextMigration)
			requireAuthorFixtureSchema(t, database.connection, "20261108000100")
			require.NoError(t, database.connection.QueryRow(t.Context(), retainedExternalLinkAcceptanceSQL).Scan(&after))
			assert.JSONEq(t, before, after)

			transaction, err := database.connection.Begin(t.Context())
			require.NoError(t, err)

			defer rollbackProvisionWriter(t, transaction)

			writeExternalLinkAcceptanceFixture(t, transaction, externalLinkAcceptanceCase{
				name: "accepted after populated upgrade", audit: true, complete: true, wrongCommand: false,
				foreignScope: false, inactiveActor: false, disabledLocale: false,
			})
			require.NoError(t, transaction.Commit(t.Context()))
			assertExternalLinkRestoreUpgradePreservesLedger(t, database)
		})
	}
}

func assertExternalLinkRestoreUpgradePreservesLedger(t *testing.T, database acceptanceDatabaseFixture) {
	t.Helper()

	const ledger = `SELECT jsonb_build_object(
        'receipts', (SELECT jsonb_agg(to_jsonb(receipt) ORDER BY actor_id, operation_code, command_id)
            FROM public.idempotency_keys AS receipt),
        'audit', (SELECT jsonb_agg(to_jsonb(event) ORDER BY id) FROM public.audit_events AS event)
    )::text`

	var before, after string

	require.NoError(t, database.connection.QueryRow(t.Context(), ledger).Scan(&before))
	applyAcceptanceMigrations(t, database.address, acceptanceNextMigration)
	requireAuthorFixtureSchema(t, database.connection, "20261113000100")
	require.NoError(t, database.connection.QueryRow(t.Context(), ledger).Scan(&after))
	assert.JSONEq(t, before, after)

	applyAcceptanceMigrations(t, database.address, acceptanceNextMigration)
	requireAuthorFixtureSchema(t, database.connection, "20261113000200")
	require.NoError(t, database.connection.QueryRow(t.Context(), ledger).Scan(&after))
	assert.JSONEq(t, before, after)
}

func seedExternalLinkUpgradeLedger(t *testing.T, database acceptanceDatabaseFixture, group string) {
	t.Helper()

	switch group {
	case linkUpgradeProvision:
		transaction, err := database.connection.Begin(t.Context())
		require.NoError(t, err)

		defer rollbackProvisionWriter(t, transaction)

		fixture := acceptanceSchemaTransaction(t, localeTestTransaction{Tx: transaction}, true, true)
		fixture.claim(t, fixture.hash[:])
		fixture.finish(t, true, int16(identity.Editor))
		require.NoError(t, transaction.Commit(t.Context()))
	case linkUpgradeDisable:
		require.NoError(t, writeAuthoritySchemaBundle(t, database, identity.DisableUser, authorityComplete))
	case linkUpgradeRole:
		require.NoError(t, writeAuthoritySchemaBundle(t, database, identity.ChangeUserRole, authorityComplete))
	default:
		seedExternalLinkUpgradeMetadata(t, database)
	}

	var operations []int16

	err := database.connection.QueryRow(t.Context(),
		"SELECT array_agg(DISTINCT operation_code ORDER BY operation_code) FROM public.idempotency_keys").Scan(&operations)
	require.NoError(t, err)

	expected := map[string][]int16{
		linkUpgradeProvision: {1}, linkUpgradeDisable: {2}, linkUpgradeRole: {3}, linkUpgradeMetadata: {4, 5, 6, 7, 8},
	}
	assert.Equal(t, expected[group], operations)
}

func seedExternalLinkUpgradeMetadata(t *testing.T, database acceptanceDatabaseFixture) {
	t.Helper()

	initial := authorCreateSQLParams(t)
	initial.Locale = string(locale.Ukrainian)
	require.NoError(t, commitAuthorSchemaReceipt(t, database, initial, authorReceiptComplete))
	_, err := commitAuthorTranslationBundle(t, database, initial, translationEditBundle)
	require.NoError(t, err)
	transaction, err := database.connection.Begin(t.Context())
	require.NoError(t, err)

	defer rollbackProvisionWriter(t, transaction)

	writeAuthorSharedFixture(t, transaction, initial, newAuthorSQLID(t), true, true)
	writeTagCreationFixture(t, transaction, tagCreationScenario{
		name: "retained tag creation", audit: true, search: true, enabled: true,
	})
	require.NoError(t, transaction.Commit(t.Context()))

	tag, err := insertTagSchemaFixture(t, database, "upgrade_tag_write", "Збережений тег", string(locale.Ukrainian))
	require.NoError(t, err)
	transaction, err = database.connection.Begin(t.Context())
	require.NoError(t, err)

	defer rollbackProvisionWriter(t, transaction)

	writeTagAcceptanceFixture(t, transaction, tag, tagWriteScenario{
		name: "retained tag write", locale: locale.Ukrainian, action: 2, add: false, unchanged: false,
		audit: true, search: true, accepted: true,
	})
	require.NoError(t, transaction.Commit(t.Context()))
}
