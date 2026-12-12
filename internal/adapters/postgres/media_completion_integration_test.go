//go:build integration

package postgres_test

import (
	"crypto/sha256"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/jobs"
)

const mediaTestLeaseMillis = 30000

const completeMediaSQL = "SELECT public.complete_media_verification($1,$2,$3,$4,$5,$6)::text"
const seedMediaClaimSQL = `WITH instant AS MATERIALIZED (SELECT clock_timestamp() AS stamp), lease AS (
    UPDATE public.jobs SET job_state = 2, attempt_count = 1, lease_owner = uuidv7(),
        updated_at = instant.stamp,
        lease_expires_at = instant.stamp + $2::integer * interval '1 millisecond'
    FROM instant WHERE id = $1 RETURNING id, lease_owner, updated_at, lease_expires_at
)
INSERT INTO public.job_attempts (job_id, attempt_number, lease_owner, started_at, lease_expires_at)
SELECT id, 1, lease_owner, updated_at, lease_expires_at FROM lease
RETURNING lease_owner::text, started_at, lease_expires_at`

type mediaCompletionClaim struct {
	upload string
	job    string
	owner  string
	lease  jobs.Lease
}

func TestCompleteMediaVerificationSettlesAndSharesBlob(t *testing.T) {
	t.Parallel()

	fixture := mediaCompletionFixture(t)
	digest := mediaFixtureDigest(t)
	first := seedMediaCompletionClaim(t, fixture.database.connection, mediaTestLeaseMillis)
	second := seedMediaCompletionClaim(t, fixture.database.connection, mediaTestLeaseMillis)

	manager := postgres.NewJobLeaseManager(fixture.connection)
	mediaID, err := manager.CompleteMediaVerification(t.Context(), first.lease, [sha256.Size]byte(digest), 64, 32)
	require.NoError(t, err)
	other := completeMediaFixture(t, fixture.connection, second, digest)
	require.True(t, mediaID.IsV7())
	require.NotNil(t, other)
	require.NotEqual(t, mediaID.String(), *other)
	_, err = manager.CompleteMediaVerification(t.Context(), first.lease, [sha256.Size]byte(digest), 64, 32)
	require.ErrorIs(t, err, application.ErrJobOwnershipLost)
	requireMediaCompletion(t, fixture.database.connection, first, mediaID.String())
	requireMediaCompletion(t, fixture.database.connection, second, *other)

	var blobs, records int

	err = fixture.database.connection.QueryRow(t.Context(), `SELECT
	    (SELECT count(*) FROM public.media_blobs), (SELECT count(*) FROM public.media)`).Scan(&blobs, &records)
	require.NoError(t, err)
	require.Equal(t, 1, blobs)
	require.Equal(t, 2, records)

	_, err = fixture.connection.Exec(t.Context(), "SELECT id FROM public.media")
	requireJobSQLState(t, err, "42501")
	_, err = fixture.connection.Exec(t.Context(), "UPDATE public.jobs SET job_state = 3")
	requireJobSQLState(t, err, "42501")
}

func TestCompleteMediaVerificationRejectsStaleAndIncompatibleBlob(t *testing.T) {
	t.Parallel()

	fixture := mediaCompletionFixture(t)
	admin := fixture.database.connection
	expired := seedMediaCompletionClaim(t, admin, 1)
	current := seedMediaCompletionClaim(t, admin, mediaTestLeaseMillis)
	awaitMediaClaimExpiry(t, admin, expired.job)
	digest := mediaFixtureDigest(t)

	require.Nil(t, completeMediaFixture(t, fixture.connection, expired, digest))

	_, err := admin.Exec(t.Context(), mediaBlobInsert, digest, 42, mediaPNG, 64, 64)
	require.NoError(t, err)

	err = fixture.connection.QueryRow(t.Context(), completeMediaSQL,
		current.job, current.owner, 1, digest, 64, 32).Scan(new(*string))
	requireJobSQLState(t, err, "23514")
	requireNoMediaCompletion(t, admin, current)
	requireNoMediaCompletion(t, admin, expired)
}

func mediaCompletionFixture(t *testing.T) apiRoleFixture {
	t.Helper()

	template, err := os.ReadFile("../../../db/roles/media-worker.sql")
	require.NoError(t, err)

	fixture := newSQLRoleFixture(t, string(template), `:"worker_role"`)
	_, err = fixture.database.connection.Exec(t.Context(), userFixtureSQL)
	require.NoError(t, err)

	return fixture
}

func seedMediaCompletionClaim(t *testing.T, admin *pgx.Conn, leaseMillis int) mediaCompletionClaim {
	t.Helper()

	command := sharedFixtureCommandID(t).String()
	upload := seedMediaFinalizationIntent(t.Context(), t, admin, command, false)

	var job, owner string

	err := admin.QueryRow(t.Context(), insertUploadFinalizationSQL,
		upload, acceptanceActorID, command, 42, mediaPNG).Scan(&job)
	require.NoError(t, err)

	var start, expires time.Time

	err = admin.QueryRow(t.Context(), seedMediaClaimSQL, job, leaseMillis).Scan(&owner, &start, &expires)
	require.NoError(t, err)

	jobID, err := identifier.Parse(job)
	require.NoError(t, err)
	ownerID, err := identifier.Parse(owner)
	require.NoError(t, err)
	lease, err := jobs.NewLease(jobs.LeaseSnapshot{
		JobID: jobID, OwnerID: ownerID, GrantedAt: start, ExpiresAt: expires,
		Attempt: 1, Kind: jobs.VerifyMediaUpload,
	})
	require.NoError(t, err)

	return mediaCompletionClaim{upload: upload, job: job, owner: owner, lease: lease}
}

func completeMediaFixture(
	t *testing.T, worker *pgx.Conn, claim mediaCompletionClaim, digest []byte,
) *string {
	t.Helper()

	var id *string

	err := worker.QueryRow(t.Context(), completeMediaSQL, claim.job, claim.owner, 1, digest, 64, 32).Scan(&id)
	require.NoError(t, err)

	return id
}

func requireMediaCompletion(t *testing.T, admin *pgx.Conn, claim mediaCompletionClaim, mediaID string) {
	t.Helper()

	var valid bool

	err := admin.QueryRow(t.Context(), `SELECT EXISTS (
	    SELECT 1 FROM public.media_upload_completions AS receipt
	    JOIN public.media_uploads AS upload ON upload.id = receipt.upload_id
	    JOIN public.media AS media ON media.id = receipt.media_id
	    JOIN public.jobs AS job ON job.id = upload.verification_job_id
	    JOIN public.job_attempts AS attempt ON attempt.job_id = job.id AND attempt.attempt_number = 1
	    WHERE receipt.upload_id = $1 AND receipt.media_id = $2 AND job.id = $3
	        AND upload.upload_state = 3 AND media.original_filename = upload.original_filename
	        AND media.created_by = upload.actor_id AND job.job_state = 3 AND attempt.outcome = 3
	        AND job.finished_at = attempt.finished_at AND receipt.completed_at = job.finished_at
	)`, claim.upload, mediaID, claim.job).Scan(&valid)
	require.NoError(t, err)
	require.True(t, valid)
}

func requireNoMediaCompletion(t *testing.T, admin *pgx.Conn, claim mediaCompletionClaim) {
	t.Helper()

	var state, records int

	err := admin.QueryRow(t.Context(), `SELECT job_state, (SELECT count(*) FROM public.media)
	    FROM public.jobs WHERE id = $1`, claim.job).Scan(&state, &records)
	require.NoError(t, err)
	require.Equal(t, 2, state)
	require.Zero(t, records)
}

func awaitMediaClaimExpiry(t *testing.T, observer *pgx.Conn, job string) {
	t.Helper()

	require.Eventually(t, func() bool {
		var expired bool

		err := observer.QueryRow(t.Context(), "SELECT lease_expires_at <= clock_timestamp() FROM public.jobs WHERE id=$1",
			job).Scan(&expired)
		require.NoError(t, err)

		return expired
	}, 4*time.Second, 10*time.Millisecond)
}

func TestCompleteMediaVerificationRollsBackAfterBlobLockWait(t *testing.T) {
	t.Parallel()

	fixture := mediaCompletionFixture(t)
	ctx := t.Context()
	admin := fixture.database.connection
	digest := mediaFixtureDigest(t)

	var blobID string

	err := admin.QueryRow(ctx, mediaBlobInsert+" RETURNING id::text", digest, 42, mediaPNG, 64, 32).Scan(&blobID)
	require.NoError(t, err)

	locked, err := admin.Begin(ctx)
	require.NoError(t, err)

	defer func() { _ = locked.Rollback(ctx) }()

	_, err = locked.Exec(ctx, "SELECT id FROM public.media_blobs WHERE id = $1 FOR UPDATE", blobID)
	require.NoError(t, err)

	observer := apiRoleConnection(t, fixture.database.address)
	claim := seedMediaCompletionClaim(t, observer, 2500)
	result := make(chan error, 1)

	go func() {
		result <- fixture.connection.QueryRow(ctx, completeMediaSQL,
			claim.job, claim.owner, 1, digest, 64, 32).Scan(new(*string))
	}()

	pid := int64(fixture.connection.PgConn().PID())

	require.Eventually(t, func() bool {
		return postgresBackendWaitingOnLock(ctx, t, observer, pid)
	}, 2*time.Second, 10*time.Millisecond)
	awaitMediaClaimExpiry(t, observer, claim.job)
	require.NoError(t, locked.Commit(ctx))

	select {
	case err = <-result:
		requireJobSQLState(t, err, "40001")
	case <-time.After(2 * time.Second):
		t.Fatal("completion did not return after releasing the blob lock")
	}

	requireNoMediaCompletion(t, observer, claim)
}

func TestCompleteMediaVerificationUpgradesAcceptedUpload(t *testing.T) {
	t.Parallel()

	fixture := newAcceptanceDatabaseFixtureAt(t, acceptanceBeforeMediaCompletion)
	admin := fixture.connection
	requireAuthorFixtureSchema(t, admin, "20261113002800")

	_, err := admin.Exec(t.Context(), userFixtureSQL)
	require.NoError(t, err)

	claim := seedMediaCompletionClaim(t, admin, mediaTestLeaseMillis)
	applyAcceptanceMigrations(t, fixture.address, acceptanceNextMigration)
	requireAuthorFixtureSchema(t, admin, "20261113002900")

	mediaID := completeMediaFixture(t, admin, claim, mediaFixtureDigest(t))
	require.NotNil(t, mediaID)
	requireMediaCompletion(t, admin, claim, *mediaID)
}

func TestCompleteMediaVerificationUpgradesUploadWithoutInitialText(t *testing.T) {
	t.Parallel()

	fixture := newAcceptanceDatabaseFixtureAt(t, acceptanceBeforeMediaInitialText)
	admin := fixture.connection
	requireAuthorFixtureSchema(t, admin, "20261113003100")

	_, err := admin.Exec(t.Context(), userFixtureSQL)
	require.NoError(t, err)

	claim := seedMediaCompletionClaim(t, admin, mediaTestLeaseMillis)
	applyAcceptanceMigrations(t, fixture.address, acceptanceNextMigration)
	requireAuthorFixtureSchema(t, admin, "20261113003200")

	mediaID := completeMediaFixture(t, admin, claim, mediaFixtureDigest(t))
	require.NotNil(t, mediaID)
	requireMediaCompletion(t, admin, claim, *mediaID)

	var translations int

	err = admin.QueryRow(t.Context(), "SELECT count(*) FROM public.media_translations WHERE media_id=$1", *mediaID).
		Scan(&translations)
	require.NoError(t, err)
	require.Zero(t, translations)
}
