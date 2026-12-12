//go:build integration

package postgres_test

import (
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/jobs"
)

const claimMediaSQL = "SELECT id::text,lease_owner::text,attempt_count FROM public.claim_media_verification_job($1)"
const renewMediaSQL = "SELECT attempt_count FROM public.renew_media_verification_job($1,$2,$3,$4)"
const readMediaWorkSQL = "SELECT upload_id::text FROM public.read_media_verification_work($1,$2,$3)"

type mediaQueueClaim struct {
	job     string
	owner   string
	attempt int
}

func TestMediaWorkerLeaseFenceAndAttemptBudget(t *testing.T) {
	t.Parallel()

	fixture := mediaCompletionFixture(t)
	ctx := t.Context()
	admin := fixture.database.connection
	worker := fixture.connection
	job, upload := seedMediaQueueJob(t, admin)

	for ordinal := 1; ordinal <= 5; ordinal++ {
		claim := readMediaClaim(t, worker, 1)
		require.Equal(t, job, claim.job)
		require.Equal(t, ordinal, claim.attempt)
		awaitMediaClaimExpiry(t, admin, job)

		err := worker.QueryRow(ctx, renewMediaSQL, job, claim.owner, ordinal, mediaTestLeaseMillis).Scan(new(int))
		require.ErrorIs(t, err, pgx.ErrNoRows)
		err = worker.QueryRow(ctx, readMediaWorkSQL, job, claim.owner, ordinal).Scan(new(string))
		require.ErrorIs(t, err, pgx.ErrNoRows)
	}

	err := worker.QueryRow(ctx, claimMediaSQL, mediaTestLeaseMillis).
		Scan(new(string), new(string), new(int))
	require.ErrorIs(t, err, pgx.ErrNoRows)
	requireMediaLeaseExhausted(t, admin, job)

	var created bool

	err = admin.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM public.media_upload_completions WHERE upload_id=$1)",
		upload).Scan(&created)
	require.NoError(t, err)
	require.False(t, created)
}

func TestMediaWorkerLeaseSkipLockedAndReadAcceptedObject(t *testing.T) {
	t.Parallel()

	fixture := mediaCompletionFixture(t)
	ctx := t.Context()
	admin := fixture.database.connection
	job, upload := seedMediaQueueJob(t, admin)
	alternate, _ := seedMediaQueueJob(t, admin)

	blocked, err := admin.Begin(ctx)
	require.NoError(t, err)

	defer func() { _ = blocked.Rollback(ctx) }()

	_, err = blocked.Exec(ctx, "SELECT id FROM public.jobs WHERE id=$1 FOR UPDATE", job)
	require.NoError(t, err)

	worker := fixture.connection
	claim := readMediaClaim(t, worker, mediaTestLeaseMillis)
	require.Equal(t, alternate, claim.job)
	require.NoError(t, blocked.Commit(ctx))

	second := apiRoleConnection(t, fixture.address)
	first := readMediaClaim(t, second, mediaTestLeaseMillis)
	require.Equal(t, job, first.job)

	var renewed int

	err = worker.QueryRow(ctx, renewMediaSQL, job, first.owner, first.attempt, 60000).Scan(&renewed)
	require.NoError(t, err)
	require.Equal(t, first.attempt, renewed)

	var object string

	err = worker.QueryRow(ctx, readMediaWorkSQL, job, first.owner, first.attempt).Scan(&object)
	require.NoError(t, err)
	require.Equal(t, upload, object)

	var failed bool

	err = worker.QueryRow(ctx, "SELECT public.fail_media_verification($1,$2,$3)", job, first.owner, first.attempt).
		Scan(&failed)
	require.NoError(t, err)
	require.True(t, failed)

	err = worker.QueryRow(ctx, readMediaWorkSQL, job, first.owner, first.attempt).Scan(&object)
	require.ErrorIs(t, err, pgx.ErrNoRows)
	_, err = worker.Exec(ctx, "SELECT id FROM public.claim_post_retention_job(1000)")
	requireJobSQLState(t, err, "42501")

	_, err = worker.Exec(ctx, "SELECT id FROM public.claim_private_local_job(11::smallint, 1000)")
	requireJobSQLState(t, err, "42501")
}

func readMediaClaim(t *testing.T, worker *pgx.Conn, grant int) mediaQueueClaim {
	t.Helper()

	var claim mediaQueueClaim

	err := worker.QueryRow(t.Context(), claimMediaSQL, grant).Scan(&claim.job, &claim.owner, &claim.attempt)
	require.NoError(t, err)

	return claim
}

func seedMediaQueueJob(t *testing.T, admin *pgx.Conn) (string, string) {
	t.Helper()

	command := sharedFixtureCommandID(t).String()
	upload := seedMediaFinalizationIntent(t.Context(), t, admin, command, false)

	var job string

	err := admin.QueryRow(t.Context(), insertUploadFinalizationSQL,
		upload, acceptanceActorID, command, 42, mediaPNG).Scan(&job)
	require.NoError(t, err)

	return job, upload
}

func requireMediaLeaseExhausted(t *testing.T, admin *pgx.Conn, job string) {
	t.Helper()

	var expired bool

	err := admin.QueryRow(t.Context(), `SELECT job_state=4 AND error_class=1 AND attempt_count=5
	    AND (SELECT count(*) FROM public.job_attempts WHERE job_id=$1 AND outcome=4 AND error_class=1)=5
	    FROM public.jobs WHERE id=$1`, job).Scan(&expired)
	require.NoError(t, err)
	require.True(t, expired)
}

func TestMediaWorkerLeaseTypedStore(t *testing.T) {
	t.Parallel()

	fixture := mediaCompletionFixture(t)
	ctx := t.Context()
	worker := postgres.NewMediaJobStore(fixture.connection)
	job, upload := seedMediaQueueJob(t, fixture.database.connection)
	grant, err := jobs.NewLeaseDuration(30 * time.Second)
	require.NoError(t, err)

	lease, found, err := worker.Claim(ctx, jobs.VerifyMediaUpload, grant)
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, job, lease.Snapshot().JobID.String())

	uploadID, observed, err := worker.ReadWork(ctx, lease)
	require.NoError(t, err)
	require.Equal(t, upload, uploadID.String())
	require.Equal(t, mediaPNG, observed.ContentType)
	require.EqualValues(t, 42, observed.ByteLength)
	require.Equal(t, "fixture-object-v1", observed.Version)
	require.NotEmpty(t, observed.ETag)
	require.False(t, observed.HasChecksum)

	renewed, heartbeat, err := worker.Heartbeat(ctx, lease, grant)
	require.NoError(t, err)
	require.True(t, heartbeat)
	require.Equal(t, lease.Snapshot().OwnerID, renewed.Snapshot().OwnerID)

	settled, err := worker.Fail(ctx, lease)
	require.NoError(t, err)
	require.True(t, settled)

	_, _, err = worker.ReadWork(ctx, lease)
	require.ErrorIs(t, err, application.ErrJobOwnershipLost)
}
