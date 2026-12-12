//go:build integration

package postgres_test

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
)

func TestPostRetentionSchedulingFollowsEditorialCommit(t *testing.T) {
	t.Parallel()

	fixture, draft, _ := postPublishReceiptFixture(t)
	ctx := t.Context()
	owner := fixture.database.connection

	var absent pgtype.UUID

	current := appendRetentionAutosaves(ctx, t, owner, draft.PostID, draft.ExpectedLocaleRevisionID, 49, absent)
	require.Empty(t, retentionJobIDs(ctx, t, owner, draft.PostID, draft.Locale, 1))

	transaction, err := owner.Begin(ctx)
	require.NoError(t, err)

	defer rollbackProvisionWriter(t, transaction)

	input := draftSQLParams(ctx, t, transaction, draft.PostID.String(), current.String())
	input.TargetPostIds, input.ExternalLinkIds = []pgtype.UUID{}, []pgtype.UUID{}
	_, err = sqlgen.New(transaction).AppendPostTranslationDraft(ctx, input)
	require.NoError(t, err)
	require.Len(t, retentionJobIDs(ctx, t, transaction, draft.PostID, draft.Locale, 1), 1)
	require.NoError(t, transaction.Rollback(ctx))
	require.Empty(t, retentionJobIDs(ctx, t, owner, draft.PostID, draft.Locale, 1))

	appendRetentionAutosaves(ctx, t, owner, draft.PostID, current, 3, absent)
	require.Len(t, retentionJobIDs(ctx, t, owner, draft.PostID, draft.Locale, 1), 1)
}

func TestPostRetentionSchedulingQueuesEditWaitingForSettlement(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()

	fixture, draft, _ := postPublishReceiptFixture(t)
	owner := fixture.database.connection

	var absent pgtype.UUID

	previous := appendRetentionAutosaves(ctx, t, owner, draft.PostID, draft.ExpectedLocaleRevisionID, 52, absent)
	lease := claimRetentionFixture(t, owner)
	jobID := lease.JobID.String()
	require.Equal(t, 2, runClaimedRetentionBatch(ctx, t, owner, jobID, lease.OwnerID.String(), lease.Attempt))

	settling, err := owner.Begin(ctx)
	require.NoError(t, err)

	defer rollbackProvisionWriter(t, settling)

	require.Zero(t, runClaimedRetentionBatch(ctx, t, settling, jobID, lease.OwnerID.String(), lease.Attempt))
	require.Equal(t, []string{jobID}, retentionJobIDs(ctx, t, settling, draft.PostID, draft.Locale, 3))
	assertPostRetentionAttemptClosed(ctx, t, settling, jobID)

	writer := apiRoleConnection(t, fixture.address)
	observer := apiRoleConnection(t, fixture.database.address)
	waiting := startWaitingRetentionEdit(ctx, t, writer, draft.PostID, previous)
	require.Eventually(t, func() bool {
		return jobFenceBackendBlocked(t, observer, int64(writer.PgConn().PID()))
	}, 3*time.Second, 10*time.Millisecond, "editor must wait for the retention transaction")
	require.NoError(t, settling.Commit(ctx))
	require.NoError(t, <-waiting)

	queued := retentionJobIDs(ctx, t, owner, draft.PostID, draft.Locale, 1)
	require.Len(t, queued, 1)
	require.NotEqual(t, jobID, queued[0])
}

func startWaitingRetentionEdit(
	ctx context.Context, t *testing.T, writer *pgx.Conn, post, previous pgtype.UUID,
) <-chan error {
	t.Helper()

	transaction, err := writer.Begin(ctx)
	require.NoError(t, err)
	input := draftSQLParams(ctx, t, transaction, post.String(), previous.String())
	input.TargetPostIds, input.ExternalLinkIds = []pgtype.UUID{}, []pgtype.UUID{}
	result := make(chan error, 1)

	go func() {
		_, saveErr := sqlgen.New(transaction).AppendPostTranslationDraft(ctx, input)
		if saveErr != nil {
			result <- saveErr

			return
		}

		result <- transaction.Commit(ctx)
	}()

	return result
}

func runClaimedRetentionBatch(
	ctx context.Context, t *testing.T, database sqlgen.DBTX, job, owner string, attempt int32,
) int {
	t.Helper()

	var removed int

	err := database.QueryRow(ctx, pruneClaimedPostSQL, job, owner, attempt).Scan(&removed)
	require.NoError(t, err)

	return removed
}

func retentionJobIDs(
	ctx context.Context, t *testing.T, database sqlgen.DBTX, post pgtype.UUID, code string, state int16,
) []string {
	t.Helper()

	var ids []string

	err := database.QueryRow(ctx, `SELECT array_agg(id::text ORDER BY id)
		FROM public.jobs WHERE job_kind = 12 AND semantic_key = $1::uuid::text || ':' || $2::text
		AND job_state = $3`, post, code, state).Scan(&ids)
	require.NoError(t, err)

	return ids
}

func assertPostRetentionAttemptClosed(ctx context.Context, t *testing.T, database sqlgen.DBTX, job string) {
	t.Helper()

	var closed bool

	err := database.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM public.job_attempts
		WHERE job_id = $1 AND outcome = 3 AND finished_at IS NOT NULL AND dispatched_at IS NULL)`, job).Scan(&closed)
	require.NoError(t, err)
	require.True(t, closed)
}

func TestPostRetentionSchedulingBackfillsPopulatedScope(t *testing.T) {
	t.Parallel()

	fixture := newAcceptanceDatabaseFixtureAt(t, acceptanceBeforePostSearch)
	for range 4 {
		applyAcceptanceMigrations(t, fixture.address, acceptanceNextMigration)
	}

	ctx := t.Context()
	owner := fixture.connection
	requireAuthorFixtureSchema(t, owner, "20261113001700")
	post := seedPostBeforePublishSchema(t, owner)
	current, err := sqlgen.New(owner).ReadLivePostDraftHead(ctx, sqlgen.ReadLivePostDraftHeadParams{
		PostID: post, Locale: schemaAuthorEnglish,
	})
	require.NoError(t, err)

	var absent pgtype.UUID

	appendRetentionAutosaves(ctx, t, owner, post, current, 52, absent)
	require.Empty(t, retentionJobIDs(ctx, t, owner, post, schemaAuthorEnglish, 1))
	applyAcceptanceMigrations(t, fixture.address, acceptanceNextMigration)
	requireAuthorFixtureSchema(t, owner, "20261113001800")
	require.Len(t, retentionJobIDs(ctx, t, owner, post, schemaAuthorEnglish, 1), 1)
	require.Empty(t, retentionJobIDs(ctx, t, owner, post, "shared", 1))
}
