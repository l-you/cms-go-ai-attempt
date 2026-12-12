//go:build integration

package postgres_test

import (
	"bytes"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
)

func TestSavePostReceiptCommit(t *testing.T) {
	t.Parallel()

	for _, scenario := range []struct {
		name  string
		state string
	}{
		{name: "valid provenance", state: ""},
		{name: "wrong sequence", state: "23514"},
		{name: "slug collision", state: "23505"},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			t.Parallel()

			fixture := newPostRevisionFixture(t)
			ownerID, _ := insertPostRevision(t, fixture.transaction)
			postID, oldRevision := insertPostRevision(t, fixture.transaction)
			require.NoError(t, fixture.transaction.Commit(t.Context()))

			transaction, err := fixture.database.connection.Begin(t.Context())
			require.NoError(t, err)
			t.Cleanup(func() { rollbackProvisionWriter(t, transaction) })

			params := draftSQLParams(t.Context(), t, transaction, postID, oldRevision)
			params.SaveKind = 1

			if scenario.state == "23505" {
				params.Slug = ownerID
			}

			params.TargetPostIds, params.ExternalLinkIds = []pgtype.UUID{}, []pgtype.UUID{}
			queries := sqlgen.New(transaction)
			saved, err := queries.AppendPostTranslationDraft(t.Context(), params)
			require.NoError(t, err)

			sequence := saved.Sequence
			if scenario.state == "23514" {
				sequence++
			}

			digest := bytes.Repeat([]byte{1}, 32)
			require.NoError(t, queries.InsertPostDraftReceipt(t.Context(), sqlgen.InsertPostDraftReceiptParams{
				ActorID: params.ActorID, CommandID: params.CommandID, RequestHash: digest,
				PostID: params.PostID, Locale: params.Locale, ChangeID: params.ChangeID,
				RevisionID: saved.ID, Sequence: sequence, RequestID: pgtype.Text{String: "fixture-draft", Valid: true},
			}))

			err = transaction.Commit(t.Context())
			reader := sqlgen.New(fixture.database.connection)
			key := sqlgen.ReadPostDraftReceiptParams{ActorID: params.ActorID, CommandID: params.CommandID}

			if scenario.state != "" {
				requireJobSQLState(t, err, scenario.state)

				_, err = reader.ReadPostDraftReceipt(t.Context(), key)
				require.ErrorIs(t, err, pgx.ErrNoRows)

				var audits int

				err = fixture.database.connection.QueryRow(t.Context(), `SELECT count(*) FROM public.audit_events
					WHERE operation_code = 12 AND command_id = $1`, params.CommandID).Scan(&audits)
				require.NoError(t, err)
				require.Zero(t, audits)

				return
			}

			require.NoError(t, err)
			receipt, err := reader.ReadPostDraftReceipt(t.Context(), key)
			require.NoError(t, err)
			require.Equal(t, digest, receipt.RequestHash)
			require.Equal(t, saved.ID, receipt.RevisionID)
			require.Equal(t, saved.Sequence, receipt.Sequence)
			assertPostDraftReceiptSurvivesPruning(t, fixture.database, params, key)
		})
	}
}
