//go:build integration

package postgres_test

import (
	"crypto/sha256"
	"fmt"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
)

type authorReceiptScenario uint8

const (
	authorReceiptComplete authorReceiptScenario = iota + 1
	authorReceiptNoAudit
	authorReceiptWrongScope
	authorReceiptWrongCommand
	authorReceiptInactiveActor
	authorReceiptUnfinished
)

func TestAuthorAcceptanceSchema(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name     string
		scenario authorReceiptScenario
	}{
		{"complete", authorReceiptComplete},
		{"missing author audit", authorReceiptNoAudit},
		{"wrong locale revision scope", authorReceiptWrongScope},
		{"different change command", authorReceiptWrongCommand},
		{"inactive actor", authorReceiptInactiveActor},
		{"unfinished claim", authorReceiptUnfinished},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			database := newAcceptanceDatabaseFixture(t)
			params := authorCreateSQLParams(t)
			err := commitAuthorSchemaReceipt(t, database, params, test.scenario)
			expected := 1

			if test.scenario == authorReceiptComplete {
				require.NoError(t, err)
				verifyAuthorSchemaReplay(t, database, params)
			} else {
				requireJobSQLState(t, err, "23514")

				expected = 0
			}

			var authors, receipts, audits int

			err = database.connection.QueryRow(t.Context(), `SELECT
                (SELECT count(*) FROM public.authors),
                (SELECT count(*) FROM public.idempotency_keys WHERE operation_code = 4),
                (SELECT count(*) FROM public.audit_events WHERE operation_code = 4)`).Scan(&authors, &receipts, &audits)
			require.NoError(t, err)
			assert.Equal(t, expected, authors)
			assert.Equal(t, expected, receipts)
			assert.Equal(t, expected, audits)
		})
	}
}

func commitAuthorSchemaReceipt(
	t *testing.T, database acceptanceDatabaseFixture,
	params sqlgen.CreateAuthorWithInitialTranslationParams, scenario authorReceiptScenario,
) error {
	t.Helper()

	transaction, err := database.connection.Begin(t.Context())
	require.NoError(t, err)

	defer rollbackProvisionWriter(t, transaction)

	_, err = transaction.Exec(t.Context(), userFixtureSQL)
	require.NoError(t, err)

	digest := sha256.Sum256([]byte("author receipt fixture"))
	err = sqlgen.New(transaction).ClaimAuthorCreation(t.Context(), sqlgen.ClaimAuthorCreationParams{
		ActorID: params.ActorID, CommandID: params.CommandID, RequestHash: digest[:],
	})
	require.NoError(t, err)

	if scenario != authorReceiptUnfinished {
		writeAuthorSchemaReceipt(t, transaction, params, scenario)
	}

	err = transaction.Commit(t.Context())
	if err != nil {
		return fmt.Errorf("commit author receipt fixture: %w", err)
	}

	return nil
}

func writeAuthorSchemaReceipt(
	t *testing.T, transaction pgx.Tx, params sqlgen.CreateAuthorWithInitialTranslationParams,
	scenario authorReceiptScenario,
) {
	t.Helper()

	create := params
	if scenario == authorReceiptWrongCommand {
		create.CommandID = newAuthorSQLID(t)
	}

	queries := sqlgen.New(transaction)
	_, err := queries.CreateAuthorWithInitialTranslation(t.Context(), create)
	require.NoError(t, err)

	if scenario == authorReceiptWrongScope {
		other := authorCreateSQLParams(t)
		other.Slug = "other-author"
		_, err = queries.CreateAuthorWithInitialTranslation(t.Context(), other)
		require.NoError(t, err)

		params.LocaleRevisionID = other.LocaleRevisionID
	}

	if scenario == authorReceiptInactiveActor {
		_, err = transaction.Exec(t.Context(), "UPDATE public.cms_users SET active = false WHERE id = $1", params.ActorID)
		require.NoError(t, err)
	}

	if scenario != authorReceiptNoAudit {
		err = queries.InsertAuthorCreationAudit(t.Context(), sqlgen.InsertAuthorCreationAuditParams{
			AuditID: newAuthorSQLID(t), ActorID: params.ActorID, AuthorID: params.AuthorID,
			CommandID: params.CommandID, RequestID: "author-schema-test",
		})
		require.NoError(t, err)
	}

	updated, err := queries.CompleteAuthorCreation(t.Context(), sqlgen.CompleteAuthorCreationParams{
		ActorID: params.ActorID, CommandID: params.CommandID, AuthorID: params.AuthorID,
		GlobalRevisionID: params.GlobalRevisionID, LocaleRevisionID: params.LocaleRevisionID,
	})
	require.NoError(t, err)
	require.EqualValues(t, 1, updated)
}

func verifyAuthorSchemaReplay(
	t *testing.T, database acceptanceDatabaseFixture, params sqlgen.CreateAuthorWithInitialTranslationParams,
) {
	t.Helper()

	queries := sqlgen.New(database.connection)
	edit := authorTranslationSQLParams(t, params, 1)
	edit.Name = "Updated after creation"
	head, err := queries.SaveAuthorTranslationRevision(t.Context(), edit)
	require.NoError(t, err)
	require.EqualValues(t, 2, head.RowVersion)

	receipt, err := queries.ReadAuthorCreationReceipt(t.Context(),
		sqlgen.ReadAuthorCreationReceiptParams{ActorID: params.ActorID, CommandID: params.CommandID})
	require.NoError(t, err)

	digest := sha256.Sum256([]byte("author receipt fixture"))
	assert.Equal(t, digest[:], receipt.RequestHash)
	assert.Equal(t, params.AuthorID, receipt.ResultAuthorID)
	assert.Equal(t, params.GlobalRevisionID, receipt.ResultAuthorGlobalRevisionID)
	assert.Equal(t, params.LocaleRevisionID, receipt.ResultAuthorLocaleRevisionID)
}
