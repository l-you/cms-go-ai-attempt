//go:build integration

package postgres_test

import (
	"bytes"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
)

func TestCreatePostReceiptAcceptance(t *testing.T) {
	t.Parallel()

	for _, scenario := range []struct {
		name  string
		state string
	}{
		{name: "matching revisions", state: ""},
		{name: "wrong command", state: "23514"},
		{name: "occupied slug", state: "23505"},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			t.Parallel()

			fixture := newPostRevisionFixture(t)
			reserved, _ := insertPostRevision(t, fixture.transaction)
			author := insertAuthorSchema(t, fixture.transaction, "creation-receipt-author")
			params := initialPostParams(t, fixture.transaction, author)

			if scenario.state == "23505" {
				params.Slug = reserved
			}

			writer := sqlgen.New(fixture.transaction)
			_, err := writer.CreatePostInitial(t.Context(), params)
			require.NoError(t, err)

			receipt := sqlgen.InsertPostCreationReceiptParams{
				ActorID: params.ActorID, CommandID: params.CommandID, RequestHash: bytes.Repeat([]byte{9}, 32),
				PostID: params.PostID, Locale: params.Locale, ChangeID: params.ChangeID, GlobalRevisionID: params.GlobalRevisionID,
				RevisionID: params.RevisionID, RequestID: "creation-receipt",
			}
			if scenario.state == "23514" {
				receipt.CommandID = params.PostID
			}

			require.NoError(t, writer.InsertPostCreationReceipt(t.Context(), receipt))
			err = fixture.transaction.Commit(t.Context())

			reader := sqlgen.New(fixture.database.connection)
			key := sqlgen.ReadPostCreationReceiptParams{ActorID: params.ActorID, CommandID: params.CommandID}

			if scenario.state != "" {
				requireJobSQLState(t, err, scenario.state)

				_, err = reader.ReadPostCreationReceipt(t.Context(), key)
				require.ErrorIs(t, err, pgx.ErrNoRows)
				assertPostCreationAudit(t, fixture.database, params, 0)

				return
			}

			require.NoError(t, err)
			saved, err := reader.ReadPostCreationReceipt(t.Context(), key)
			require.NoError(t, err)
			require.Equal(t, receipt.RequestHash, saved.RequestHash)
			require.Equal(t, receipt.GlobalRevisionID, saved.GlobalRevisionID)
			require.Equal(t, receipt.RevisionID, saved.RevisionID)

			assertPostCreationAudit(t, fixture.database, params, 1)
		})
	}
}

func assertPostCreationAudit(
	t *testing.T, database acceptanceDatabaseFixture, params sqlgen.CreatePostInitialParams, expected int,
) {
	t.Helper()

	var audits int

	err := database.connection.QueryRow(t.Context(), `SELECT count(*) FROM public.audit_events
		WHERE operation_code = 13 AND action_code = 25 AND target_post_id = $1
		AND actor_id = $2 AND command_id = $3 AND request_id = 'creation-receipt' AND metadata = '{}'::jsonb`,
		params.PostID, params.ActorID, params.CommandID).Scan(&audits)
	require.NoError(t, err)
	assertion := require.New(t)
	assertion.Equal(expected, audits)
}
