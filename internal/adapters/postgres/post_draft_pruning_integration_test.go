//go:build integration

package postgres_test

import (
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
)

func assertPostDraftReceiptSurvivesPruning(
	t *testing.T,
	database acceptanceDatabaseFixture,
	first sqlgen.AppendPostTranslationDraftParams,
	key sqlgen.ReadPostDraftReceiptParams,
) {
	t.Helper()

	transaction, err := database.connection.Begin(t.Context())
	require.NoError(t, err)
	t.Cleanup(func() { rollbackProvisionWriter(t, transaction) })

	second := draftSQLParams(t.Context(), t, transaction, first.PostID.String(), first.RevisionID.String())
	second.TargetPostIds, second.ExternalLinkIds = []pgtype.UUID{}, []pgtype.UUID{}

	_, err = sqlgen.New(transaction).AppendPostTranslationDraft(t.Context(), second)
	require.NoError(t, err)
	require.NoError(t, transaction.Commit(t.Context()))

	_, err = database.connection.Exec(t.Context(),
		"DELETE FROM public.post_translation_revisions WHERE id = $1", first.RevisionID)
	require.NoError(t, err)

	receipt, err := sqlgen.New(database.connection).ReadPostDraftReceipt(t.Context(), key)
	require.NoError(t, err)
	require.Equal(t, first.RevisionID, receipt.RevisionID)
}
