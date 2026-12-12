//go:build integration

package postgres_test

import (
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
)

func TestSavePostSharedReceipt(t *testing.T) {
	t.Parallel()

	for _, scenario := range []struct {
		name  string
		state string
	}{
		{name: "matching", state: ""},
		{name: "wrong sequence", state: "23503"},
		{name: "wrong command", state: "23514"},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			t.Parallel()

			fixture := newPostRevisionFixture(t)
			author := insertAuthorSchema(t, fixture.transaction, "shared-receipt-author")
			initial := initialPostParams(t, fixture.transaction, author)
			writer := sqlgen.New(fixture.transaction)
			_, err := writer.CreatePostInitial(t.Context(), initial)
			require.NoError(t, err)
			require.NoError(t, fixture.transaction.Commit(t.Context()))

			transaction, err := fixture.database.connection.Begin(t.Context())
			require.NoError(t, err)
			t.Cleanup(func() { rollbackProvisionWriter(t, transaction) })

			params := sharedPostParams(t, transaction, initial)
			writer = sqlgen.New(transaction)
			saved, err := writer.AppendPostSharedDraft(t.Context(), params)
			require.NoError(t, err)

			receipt := sqlgen.InsertPostSharedReceiptParams{
				ActorID: params.ActorID, CommandID: params.CommandID, RequestHash: make([]byte, 32),
				PostID: params.PostID, ChangeID: params.ChangeID, RevisionID: saved.ID,
				Sequence: saved.Sequence, RequestID: "shared-save",
			}

			switch scenario.state {
			case "23503":
				receipt.Sequence++
			case "23514":
				receipt.CommandID = initial.CommandID
			}

			require.NoError(t, writer.InsertPostSharedReceipt(t.Context(), receipt))

			err = transaction.Commit(t.Context())
			if scenario.state != "" {
				requireJobSQLState(t, err, scenario.state)
			} else {
				require.NoError(t, err)
			}

			params.CommandID = receipt.CommandID
			assertPostSharedReceiptState(t, fixture.database, initial, params, scenario.state != "")
		})
	}
}

func assertPostSharedReceiptState(
	t *testing.T, database acceptanceDatabaseFixture, initial sqlgen.CreatePostInitialParams,
	params sqlgen.AppendPostSharedDraftParams, rejected bool,
) {
	t.Helper()

	receipt, err := sqlgen.New(database.connection).ReadPostSharedReceipt(t.Context(), sqlgen.ReadPostSharedReceiptParams{
		ActorID: params.ActorID, CommandID: params.CommandID,
	})

	expectedHead, expectedAudits := params.RevisionID, 1

	if rejected {
		require.ErrorIs(t, err, pgx.ErrNoRows)

		expectedHead, expectedAudits = initial.GlobalRevisionID, 0
	} else {
		require.NoError(t, err)
		require.Equal(t, expectedHead, receipt.RevisionID)
		require.EqualValues(t, 2, receipt.Sequence)
	}

	var audits int

	err = database.connection.QueryRow(t.Context(), `SELECT count(*) FROM public.audit_events
		WHERE operation_code = 14 AND action_code = 26 AND target_post_id = $1
			AND actor_id = $2 AND command_id = $3 AND request_id = 'shared-save' AND metadata = '{}'::jsonb`,
		params.PostID, params.ActorID, params.CommandID).Scan(&audits)
	require.NoError(t, err)
	require.Equal(t, expectedAudits, audits)

	var head string

	err = database.connection.QueryRow(t.Context(),
		"SELECT draft_global_revision_id::text FROM public.posts WHERE id = $1", params.PostID).Scan(&head)
	require.NoError(t, err)
	require.Equal(t, expectedHead.String(), head)
}
