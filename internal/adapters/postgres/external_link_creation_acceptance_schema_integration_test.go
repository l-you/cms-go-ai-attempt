//go:build integration

package postgres_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestExternalLinkCreationSchemaRequiresCompleteAcceptance(t *testing.T) {
	t.Parallel()

	for _, scenario := range []externalLinkAcceptanceCase{
		{name: "complete link bundle", audit: true, complete: true, wrongCommand: false,
			foreignScope: false, inactiveActor: false, disabledLocale: false},
		{name: "disabled registered link locale", audit: true, complete: true, wrongCommand: false,
			foreignScope: false, inactiveActor: false, disabledLocale: true},
		{name: "link without audit", audit: false, complete: true, wrongCommand: false,
			foreignScope: false, inactiveActor: false, disabledLocale: false},
		{name: "uncompleted link claim", audit: false, complete: false, wrongCommand: false,
			foreignScope: false, inactiveActor: false, disabledLocale: false},
		{name: "foreign localized receipt", audit: true, complete: true, wrongCommand: false,
			foreignScope: true, inactiveActor: false, disabledLocale: false},
		{name: "unrelated link command", audit: true, complete: true, wrongCommand: true,
			foreignScope: false, inactiveActor: false, disabledLocale: false},
		{name: "inactive link creator", audit: true, complete: true, wrongCommand: false,
			foreignScope: false, inactiveActor: true, disabledLocale: false},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			t.Parallel()

			database := newAcceptanceDatabaseFixture(t)
			_, err := database.connection.Exec(t.Context(), userFixtureSQL)
			require.NoError(t, err)

			if scenario.disabledLocale {
				_, err = database.connection.Exec(t.Context(), "UPDATE public.locales SET enabled = false WHERE code = 'uk-UA'")
				require.NoError(t, err)
			}

			transaction, err := database.connection.Begin(t.Context())
			require.NoError(t, err)

			defer rollbackProvisionWriter(t, transaction)

			writeExternalLinkAcceptanceFixture(t, transaction, scenario)
			err = transaction.Commit(t.Context())

			if scenario.audit && scenario.complete && !scenario.wrongCommand &&
				!scenario.foreignScope && !scenario.inactiveActor {
				require.NoError(t, err)
				requireExternalLinkAcceptanceRows(t, database, 7)
			} else {
				requireJobSQLState(t, err, "23514")
				requireExternalLinkAcceptanceRows(t, database, 0)
			}
		})
	}
}
