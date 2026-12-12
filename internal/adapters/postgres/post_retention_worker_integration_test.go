//go:build integration

package postgres_test

import (
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres"
	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/jobs"
)

func TestPostRetentionWorkerClaimsRenewsAndSettlesScopedJob(t *testing.T) {
	t.Parallel()

	fixture, draft, _ := postPublishReceiptFixture(t)
	ctx := t.Context()
	owner := fixture.database.connection

	var absent pgtype.UUID

	appendRetentionAutosaves(ctx, t, owner, draft.PostID, draft.ExpectedLocaleRevisionID, 52, absent)
	identityJob := insertIdentityJob(t, owner)
	jobID := queueRetentionFixture(t, owner, draft.PostID, draft.Locale)

	runAsRetentionWorker(t, owner, func(transaction pgx.Tx) {
		var claimed, leaseOwner string

		var attempt int32

		err := transaction.QueryRow(ctx, `SELECT id::text, lease_owner::text, attempt_count
			FROM public.claim_post_retention_job(30000)`).Scan(&claimed, &leaseOwner, &attempt)
		require.NoError(t, err)
		require.Equal(t, jobID, claimed)

		var renewed string

		err = transaction.QueryRow(ctx, `SELECT id::text
			FROM public.renew_post_retention_job($1, $2, $3, 40000)`, jobID, leaseOwner, attempt).Scan(&renewed)
		require.NoError(t, err)
		require.Equal(t, jobID, renewed)
		require.Equal(t, 2, runClaimedRetentionBatch(ctx, t, transaction, jobID, leaseOwner, attempt))
		require.Zero(t, runClaimedRetentionBatch(ctx, t, transaction, jobID, leaseOwner, attempt))
	})

	var state int16

	err := owner.QueryRow(ctx, "SELECT job_state FROM public.jobs WHERE id = $1", identityJob).Scan(&state)
	require.NoError(t, err)
	require.EqualValues(t, 1, state)
	require.Equal(t, []string{jobID}, retentionJobIDs(ctx, t, owner, draft.PostID, draft.Locale, 3))
}

func TestPostRetentionWorkerAdapterDrainsThroughDedicatedLogin(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	fixture := newRetentionWorkerRoleFixture(t)
	require.NoError(t, postgres.NewPostRetentionWorkerReadiness(fixture.connection).Ready(ctx))
	require.Error(t, postgres.NewPostRetentionWorkerReadiness(fixture.database.connection).Ready(ctx))
	owner := fixture.database.connection
	post := seedPostBeforePublishSchema(t, owner)
	initial, err := sqlgen.New(owner).ReadLivePostDraftHead(ctx, sqlgen.ReadLivePostDraftHeadParams{
		PostID: post, Locale: schemaAuthorEnglish,
	})
	require.NoError(t, err)

	var absent pgtype.UUID

	appendRetentionAutosaves(ctx, t, owner, post, initial, 52, absent)

	duration, err := jobs.NewLeaseDuration(30 * time.Second)
	require.NoError(t, err)

	claimStore := postgres.NewPostRetentionJobStore(fixture.connection)
	lease, found, err := claimStore.Claim(ctx, jobs.PrunePostAutosaves, duration)
	require.NoError(t, err)
	require.True(t, found)

	heartbeatStore := postgres.NewPostRetentionJobStore(apiRoleConnection(t, fixture.address))
	renewed, found, err := heartbeatStore.Heartbeat(ctx, lease, duration)
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, lease.Snapshot().OwnerID, renewed.Snapshot().OwnerID)

	executor, err := application.NewPostRetentionExecutor(claimStore)
	require.NoError(t, err)
	require.NoError(t, executor.Execute(ctx, renewed))
	assertPostRetentionAttemptClosed(ctx, t, owner, lease.Snapshot().JobID.String())

	_, err = fixture.connection.Exec(ctx, "SELECT id FROM public.jobs")
	requireJobSQLState(t, err, "42501")

	_, err = claimStore.PruneBatch(ctx, renewed)
	require.ErrorIs(t, err, application.ErrJobOwnershipLost)
}

func TestPostRetentionWorkerReadinessRejectsMissingAndExcessGrants(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	fixture := newRetentionWorkerRoleFixture(t)
	owner := fixture.database.connection
	role := pgx.Identifier{fixture.role}.Sanitize()
	probe := postgres.NewPostRetentionWorkerReadiness(fixture.connection)

	_, err := owner.Exec(ctx, "REVOKE EXECUTE ON FUNCTION public.claim_post_retention_job(integer) FROM "+role)
	require.NoError(t, err)
	require.Error(t, probe.Ready(ctx))
	_, err = owner.Exec(ctx, "GRANT EXECUTE ON FUNCTION public.claim_post_retention_job(integer) TO "+role)
	require.NoError(t, err)
	require.NoError(t, probe.Ready(ctx))
	_, err = owner.Exec(ctx, "GRANT SELECT (id) ON public.jobs TO "+role)
	require.NoError(t, err)
	require.Error(t, probe.Ready(ctx))
}

func newRetentionWorkerRoleFixture(t *testing.T) apiRoleFixture {
	t.Helper()

	template, err := os.ReadFile("../../../db/roles/post-retention-worker.sql")
	require.NoError(t, err)

	return newSQLRoleFixture(t, string(template), `:"worker_role"`)
}
