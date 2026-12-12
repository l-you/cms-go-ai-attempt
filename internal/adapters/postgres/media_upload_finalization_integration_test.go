//go:build integration

package postgres_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"
)

const insertUploadFinalizationSQL = `INSERT INTO public.media_upload_finalizations (
    upload_id, actor_id, command_id, job_id, observed_length, observed_mime, object_etag, object_version
) VALUES ($1, $2, $3, uuidv7(), $4, $5, '"0123456789abcdef"', 'fixture-object-v1')
ON CONFLICT (upload_id) DO NOTHING RETURNING job_id::text`

func TestUploadFinalizationQueuesExactlyOneJob(t *testing.T) {
	t.Parallel()

	fixture := authorCreationStoreFixture(t)
	ctx := t.Context()
	owner := fixture.database.connection
	uploadID := seedMediaFinalizationIntent(ctx, t, owner, acceptanceCommandID, false)

	var jobID string

	err := fixture.connection.QueryRow(ctx, insertUploadFinalizationSQL,
		uploadID, acceptanceActorID, acceptanceCommandID, 42, mediaPNG).Scan(&jobID)
	require.NoError(t, err)
	require.NotEmpty(t, jobID)

	err = fixture.connection.QueryRow(ctx, insertUploadFinalizationSQL,
		uploadID, acceptanceActorID, acceptanceCommandID, 42, mediaPNG).Scan(new(string))
	require.ErrorIs(t, err, pgx.ErrNoRows)
	assertMediaFinalizationLedger(ctx, t, owner, uploadID, jobID)
}

func TestUploadFinalizationRejectsInvalidDeclarations(t *testing.T) {
	t.Parallel()

	fixture := authorCreationStoreFixture(t)
	ctx := t.Context()
	owner := fixture.database.connection
	uploadID := seedMediaFinalizationIntent(ctx, t, owner, acceptanceCommandID, false)

	err := fixture.connection.QueryRow(ctx, insertUploadFinalizationSQL,
		uploadID, acceptanceActorID, acceptanceCommandID, 43, mediaPNG).Scan(new(string))
	requireJobSQLState(t, err, "23514")

	err = fixture.connection.QueryRow(ctx, insertUploadFinalizationSQL,
		uploadID, acceptanceActorID, sharedFixtureCommandID(t).String(), 42, mediaPNG).Scan(new(string))
	requireJobSQLState(t, err, "23503")

	expiredCommand := sharedFixtureCommandID(t).String()
	expired := seedMediaFinalizationIntent(ctx, t, owner, expiredCommand, true)
	err = fixture.connection.QueryRow(ctx, insertUploadFinalizationSQL,
		expired, acceptanceActorID, expiredCommand, 42, mediaPNG).Scan(new(string))
	requireJobSQLState(t, err, "23514")

	var jobs int

	err = owner.QueryRow(ctx, "SELECT count(*) FROM public.jobs WHERE job_kind = 11").Scan(&jobs)
	require.NoError(t, err)
	require.Zero(t, jobs)
}

func seedMediaFinalizationIntent(
	ctx context.Context, t *testing.T, owner *pgx.Conn, command string, expired bool,
) string {
	t.Helper()

	statement := uploadIntentInsertSQL
	if expired {
		statement = strings.Replace(statement, "statement_timestamp()", "statement_timestamp() - interval '20 minutes'", 1)
	}

	var uploadID string

	err := owner.QueryRow(ctx, statement, acceptanceActorID, command, make([]byte, 32),
		"example.png", mediaPNG, 42).Scan(&uploadID, new(string), new(time.Time), new(time.Time))
	require.NoError(t, err)

	return uploadID
}

func assertMediaFinalizationLedger(ctx context.Context, t *testing.T, owner *pgx.Conn, uploadID, jobID string) {
	t.Helper()

	var linked bool

	err := owner.QueryRow(ctx, `SELECT EXISTS (
		SELECT 1 FROM public.media_uploads AS upload JOIN public.jobs AS job ON job.id = upload.verification_job_id
		WHERE upload.id = $1 AND upload.upload_state = 2 AND job.id = $2 AND job.job_kind = 11
			AND job.semantic_key = upload.id::text AND job.payload = jsonb_build_object('uploadId', upload.id)
			AND job.created_by = upload.actor_id
	)`, uploadID, jobID).Scan(&linked)
	require.NoError(t, err)
	require.True(t, linked)

	var jobs int

	err = owner.QueryRow(ctx, "SELECT count(*) FROM public.jobs WHERE job_kind = 11").Scan(&jobs)
	require.NoError(t, err)
	require.Equal(t, 1, jobs)
}

func TestUploadFinalizationConcurrentRetry(t *testing.T) {
	t.Parallel()

	fixture := authorCreationStoreFixture(t)

	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()

	owner := fixture.database.connection
	uploadID := seedMediaFinalizationIntent(ctx, t, owner, acceptanceCommandID, false)
	first, err := fixture.connection.Begin(ctx)
	require.NoError(t, err)

	defer func() { _ = first.Rollback(context.WithoutCancel(ctx)) }()

	var jobID string

	err = first.QueryRow(ctx, insertUploadFinalizationSQL,
		uploadID, acceptanceActorID, acceptanceCommandID, 42, mediaPNG).Scan(&jobID)
	require.NoError(t, err)

	second := apiRoleConnection(t, fixture.address)
	waiting := int64(second.PgConn().PID())
	result := make(chan error, 1)

	go func() {
		result <- second.QueryRow(ctx, insertUploadFinalizationSQL,
			uploadID, acceptanceActorID, acceptanceCommandID, 42, mediaPNG).Scan(new(string))
	}()

	require.Eventually(t, func() bool {
		return postgresBackendWaitingOnLock(ctx, t, owner, waiting)
	}, 2*time.Second, 10*time.Millisecond)
	require.NoError(t, first.Commit(ctx))

	select {
	case secondErr := <-result:
		require.ErrorIs(t, secondErr, pgx.ErrNoRows)
	case <-ctx.Done():
		t.Fatal("concurrent finalization did not return")
	}

	assertMediaFinalizationLedger(ctx, t, owner, uploadID, jobID)
}

func TestUploadFinalizationRollsBackAndRejectsOrphanJob(t *testing.T) {
	t.Parallel()

	fixture := authorCreationStoreFixture(t)
	ctx := t.Context()
	owner := fixture.database.connection
	uploadID := seedMediaFinalizationIntent(ctx, t, owner, acceptanceCommandID, false)
	transaction, err := fixture.connection.Begin(ctx)
	require.NoError(t, err)

	defer func() { _ = transaction.Rollback(context.WithoutCancel(ctx)) }()

	var jobID string

	err = transaction.QueryRow(ctx, insertUploadFinalizationSQL,
		uploadID, acceptanceActorID, acceptanceCommandID, 42, mediaPNG).Scan(&jobID)
	require.NoError(t, err)
	require.NoError(t, transaction.Rollback(ctx))

	assertUploadFinalizationUncommitted(ctx, t, owner, uploadID)
	_, err = fixture.connection.Exec(ctx, `INSERT INTO public.jobs(id, job_kind, semantic_key, payload, created_by)
		VALUES (uuidv7(), 11, $1, jsonb_build_object('uploadId', $1::text), $2)`, uploadID, acceptanceActorID)
	requireJobSQLState(t, err, "23514")
	assertUploadFinalizationUncommitted(ctx, t, owner, uploadID)
}

func assertUploadFinalizationUncommitted(ctx context.Context, t *testing.T, owner *pgx.Conn, uploadID string) {
	t.Helper()

	var unchanged bool

	err := owner.QueryRow(ctx, `SELECT upload_state = 1 AND verification_job_id IS NULL
		AND NOT EXISTS (SELECT 1 FROM public.media_upload_finalizations)
		AND NOT EXISTS (SELECT 1 FROM public.jobs WHERE job_kind = 11)
		FROM public.media_uploads WHERE id = $1`, uploadID).Scan(&unchanged)
	require.NoError(t, err)
	require.True(t, unchanged)
}

func TestUploadFinalizationPopulatedUpgrade(t *testing.T) {
	t.Parallel()

	fixture := newAcceptanceDatabaseFixtureAt(t, acceptanceBeforeUploadFinalization)
	owner := fixture.connection
	requireAuthorFixtureSchema(t, owner, "20261113002700")

	ctx := t.Context()
	_, err := owner.Exec(ctx, userFixtureSQL)
	require.NoError(t, err)

	uploadID := seedMediaFinalizationIntent(ctx, t, owner, acceptanceCommandID, false)
	applyAcceptanceMigrations(t, fixture.address, acceptanceNextMigration)
	requireAuthorFixtureSchema(t, owner, "20261113002800")
	assertUploadFinalizationUncommitted(ctx, t, owner, uploadID)

	var jobID string

	err = owner.QueryRow(ctx, insertUploadFinalizationSQL,
		uploadID, acceptanceActorID, acceptanceCommandID, 42, mediaPNG).Scan(&jobID)
	require.NoError(t, err)
	assertMediaFinalizationLedger(ctx, t, owner, uploadID, jobID)
}

func TestUploadFinalizationEnforcesDeclaredChecksum(t *testing.T) {
	t.Parallel()

	fixture := authorCreationStoreFixture(t)
	ctx := t.Context()
	owner := fixture.database.connection
	uploadID := seedMediaFinalizationIntent(ctx, t, owner, acceptanceCommandID, false)
	digest := make([]byte, 32)
	_, err := owner.Exec(ctx, "UPDATE public.media_uploads SET checksum_sha256 = $2 WHERE id = $1", uploadID, digest)
	require.NoError(t, err)

	err = fixture.connection.QueryRow(ctx, insertUploadFinalizationSQL,
		uploadID, acceptanceActorID, acceptanceCommandID, 42, mediaPNG).Scan(new(string))
	requireJobSQLState(t, err, "23514")
	assertUploadFinalizationUncommitted(ctx, t, owner, uploadID)

	sqlWithChecksum := strings.Replace(
		insertUploadFinalizationSQL, "observed_mime,", "observed_mime, observed_checksum,", 1,
	)
	sqlWithChecksum = strings.Replace(sqlWithChecksum, "$4, $5,", "$4, $5, $6,", 1)
	digest[0] = 1
	err = fixture.connection.QueryRow(ctx, sqlWithChecksum,
		uploadID, acceptanceActorID, acceptanceCommandID, 42, mediaPNG, digest).Scan(new(string))
	requireJobSQLState(t, err, "23514")
	assertUploadFinalizationUncommitted(ctx, t, owner, uploadID)

	digest[0] = 0

	var jobID string

	err = fixture.connection.QueryRow(ctx, sqlWithChecksum,
		uploadID, acceptanceActorID, acceptanceCommandID, 42, mediaPNG, digest).Scan(&jobID)
	require.NoError(t, err)
	assertMediaFinalizationLedger(ctx, t, owner, uploadID, jobID)
}
