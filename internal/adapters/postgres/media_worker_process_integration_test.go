//go:build integration && s3integration

package postgres_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"image"
	"image/png"
	"net/http"
	"os"
	"os/exec"
	"syscall"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/testfixture/processcoverage"

	"github.com/RevoTale/cms-go/internal/adapters/postgres"
	"github.com/RevoTale/cms-go/internal/adapters/s3"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/media"
	"github.com/RevoTale/cms-go/internal/testfixture/rustfs"
)

func TestNativeMediaWorkerReclaimsAfterBlobWrite(t *testing.T) {
	t.Parallel()

	fixture := mediaCompletionFixture(t)
	ctx := t.Context()
	admin := fixture.database.connection
	storage := rustfs.Start(ctx, t)
	storage.EnableVersioning(ctx, t)

	var payload bytes.Buffer

	require.NoError(t, png.Encode(&payload, image.NewRGBA(image.Rect(0, 0, 3, 2))))

	job, blob := queueProcessMedia(t, admin, storage, payload.Bytes())
	release := lockMediaRegistration(t, admin, blob)
	observer := apiRoleConnection(t, fixture.database.address)
	first := startNativeMediaWorker(t, fixture.address, storage)
	version := waitNativeMediaBlob(t, storage, blob)
	waitForNativeMediaRegistration(t, observer, fixture.role)

	require.NoError(t, first.command.Process.Kill())
	<-first.done
	require.Error(t, first.waitError)

	// The server can finish an in-flight statement after the client process dies.
	awaitMediaClaimExpiry(t, observer, job)
	require.NoError(t, release(ctx))

	second := startNativeMediaWorker(t, fixture.address, storage)
	waitNativeMediaState(t, observer, job, 3)
	require.Equal(t, version, waitNativeMediaBlob(t, storage, blob))
	assertNativeMediaRestarted(t, observer, job)
	stopNativeMediaWorker(t, second)
}

func TestNativeMediaWorkerRejectsMalformedImage(t *testing.T) {
	t.Parallel()

	fixture := mediaCompletionFixture(t)
	storage := rustfs.Start(t.Context(), t)
	job, blob := queueProcessMedia(t, fixture.database.connection, storage, []byte("invalid PNG"))
	process := startNativeMediaWorker(t, fixture.address, storage)

	waitNativeMediaState(t, fixture.database.connection, job, 4)
	response := storage.SignedEmptyRequest(t.Context(), t, http.MethodHead, "/"+rustfs.Bucket+"/"+blob.Key())
	require.NoError(t, response.Body.Close())
	require.Equal(t, http.StatusNotFound, response.StatusCode)
	stopNativeMediaWorker(t, process)
}

func queueProcessMedia(
	t *testing.T, admin *pgx.Conn, storage rustfs.Fixture, data []byte,
) (string, media.BlobIdentity) {
	t.Helper()

	command := sharedFixtureCommandID(t)
	digest := sha256.Sum256(data)
	blob, err := media.NewBlobIdentity(digest, int64(len(data)))
	require.NoError(t, err)

	intent := createProcessMediaIntent(t, admin, command, data)
	observed := storeProcessMedia(t, storage, intent, data, digest)

	var job string

	err = admin.QueryRow(t.Context(), `INSERT INTO public.media_upload_finalizations (
	    upload_id, actor_id, command_id, job_id, observed_length, observed_mime,
	    observed_checksum, object_etag, object_version)
	    VALUES ($1,$2,$3,uuidv7(),$4,$5,$6,$7,nullif($8,'')) RETURNING job_id::text`,
		intent.ID.String(), acceptanceActorID, command.String(), observed.ByteLength, observed.ContentType,
		observed.Checksum[:], observed.ETag, observed.Version).Scan(&job)
	require.NoError(t, err)

	return job, blob
}

func createProcessMediaIntent(
	t *testing.T, admin *pgx.Conn, command identifier.ID, data []byte,
) application.MediaUploadIntent {
	t.Helper()

	var uploadID string

	var intent application.MediaUploadIntent

	err := admin.QueryRow(t.Context(), uploadIntentInsertSQL, acceptanceActorID, command.String(),
		make([]byte, sha256.Size), "fixture.png", mediaPNG, len(data)).
		Scan(&uploadID, &intent.TemporaryKey, &intent.CreatedAt, &intent.ExpiresAt)
	require.NoError(t, err)

	intent.ID, err = identifier.Parse(uploadID)
	require.NoError(t, err)

	_, err = admin.Exec(t.Context(), `UPDATE public.media_uploads
	    SET initial_locale=$2, initial_alt_text=$3, initial_caption='' WHERE id=$1`,
		uploadID, schemaAuthorUkrainian, fixtureMediaAlt)
	require.NoError(t, err)

	return intent
}

func storeProcessMedia(
	t *testing.T, storage rustfs.Fixture, intent application.MediaUploadIntent, data []byte, digest [sha256.Size]byte,
) application.MediaUploadObservation {
	t.Helper()

	ctx := t.Context()
	credentials := s3.StaticUploadCredentials(storage.Credentials.AccessKeyID, storage.Credentials.SecretAccessKey)
	signer, err := s3.NewUploadSigner(storage.Endpoint, rustfs.Bucket, rustfs.Region, credentials)
	require.NoError(t, err)

	metadata, err := media.NewUploadMetadata("fixture.png", mediaPNG, int64(len(data)), digest[:])
	require.NoError(t, err)

	grant, err := signer.SignMediaUploadPUT(ctx, intent, metadata, time.Now())
	require.NoError(t, err)

	request, err := http.NewRequestWithContext(ctx, http.MethodPut, grant.URL(), bytes.NewReader(data))
	if err != nil {
		t.Fatal("create fixture PUT request")
	}

	request.Header.Set("Content-Type", mediaPNG)
	request.Header.Set("X-Amz-Checksum-Sha256", grant.ChecksumSHA256)

	response, err := storage.Client.Do(request)
	if err != nil {
		t.Fatal("send fixture PUT request")
	}

	require.NoError(t, response.Body.Close())
	require.Equal(t, http.StatusOK, response.StatusCode)

	head, err := s3.NewUploadHeadReader(storage.Endpoint, rustfs.Bucket, rustfs.Region, credentials)
	require.NoError(t, err)
	observation, err := head.ReadMediaUploadHead(ctx, intent.ID)
	require.NoError(t, err)
	require.True(t, observation.HasChecksum)

	return observation
}

type mediaWorkerProcess struct {
	command   *exec.Cmd
	done      chan struct{}
	waitError error
}

func startNativeMediaWorker(t *testing.T, address string, storage rustfs.Fixture) *mediaWorkerProcess {
	t.Helper()

	command := exec.CommandContext(t.Context(), "../../../bin/cms-worker", "media")
	command.Env = []string{
		"CMS_ENV=test", "CMS_WORKER_DATABASE_URL=" + address,
		"CMS_WORKER_IDLE_WAIT=20ms", "CMS_WORKER_ERROR_WAIT=40ms", "CMS_WORKER_LEASE=3s",
		"CMS_WORKER_S3_ENDPOINT=" + storage.Endpoint, "CMS_WORKER_S3_UPLOAD_BUCKET=" + rustfs.Bucket,
		"CMS_WORKER_S3_BLOB_BUCKET=" + rustfs.Bucket, "CMS_WORKER_S3_REGION=" + rustfs.Region,
		"CMS_WORKER_S3_ACCESS_KEY_ID=" + storage.Credentials.AccessKeyID,
		"CMS_WORKER_S3_SECRET_ACCESS_KEY=" + storage.Credentials.SecretAccessKey,
	}

	require.NoError(t, processcoverage.Configure(command, "../../..", os.Getenv("CMS_TEST_COVERAGE_DIR")))

	require.NoError(t, command.Start())

	process := &mediaWorkerProcess{command: command, done: make(chan struct{}), waitError: nil}
	go func() {
		defer close(process.done)

		process.waitError = command.Wait()
	}()

	t.Cleanup(func() {
		_ = command.Process.Kill()

		<-process.done
	})

	return process
}

func stopNativeMediaWorker(t *testing.T, process *mediaWorkerProcess) {
	t.Helper()

	err := process.command.Process.Signal(syscall.SIGTERM)
	if !errors.Is(err, os.ErrProcessDone) {
		require.NoError(t, err)
	}

	select {
	case <-process.done:
		require.NoError(t, process.waitError)
	case <-time.After(5 * time.Second):
		t.Fatal("media worker did not stop on SIGTERM")
	}
}

func lockMediaRegistration(t *testing.T, admin *pgx.Conn, blob media.BlobIdentity) func(context.Context) error {
	t.Helper()

	digest := blob.SHA256()

	var stored string

	err := admin.QueryRow(t.Context(), mediaBlobInsert+" RETURNING id::text",
		digest[:], blob.ByteLength(), mediaPNG, 3, 2).Scan(&stored)
	require.NoError(t, err)

	lock, err := admin.Begin(t.Context())
	require.NoError(t, err)
	t.Cleanup(func() { _ = lock.Rollback(context.WithoutCancel(t.Context())) })

	_, err = lock.Exec(t.Context(), "SELECT id FROM public.media_blobs WHERE id=$1 FOR UPDATE", stored)
	require.NoError(t, err)

	return lock.Rollback
}

func waitNativeMediaBlob(t *testing.T, storage rustfs.Fixture, blob media.BlobIdentity) string {
	t.Helper()

	var version string

	require.Eventually(t, func() bool {
		response := storage.SignedEmptyRequest(t.Context(), t, http.MethodHead, "/"+rustfs.Bucket+"/"+blob.Key())
		_ = response.Body.Close()
		version = response.Header.Get("X-Amz-Version-Id")

		return response.StatusCode == http.StatusOK && version != ""
	}, 5*time.Second, 20*time.Millisecond)

	return version
}

func waitForNativeMediaRegistration(t *testing.T, observer *pgx.Conn, role string) {
	t.Helper()

	require.Eventually(t, func() bool {
		var locked bool

		err := observer.QueryRow(t.Context(), `SELECT EXISTS (SELECT 1 FROM pg_stat_activity WHERE usename=$1
		    AND wait_event_type='Lock' AND query LIKE '%public.complete_media_verification%')`, role).Scan(&locked)
		require.NoError(t, err)

		return locked
	}, 3*time.Second, 10*time.Millisecond)
}

func waitNativeMediaState(t *testing.T, owner *pgx.Conn, job string, expected int) {
	t.Helper()

	require.Eventually(t, func() bool {
		var state int

		err := owner.QueryRow(t.Context(), "SELECT job_state FROM public.jobs WHERE id=$1", job).Scan(&state)
		require.NoError(t, err)

		return state == expected
	}, 6*time.Second, 20*time.Millisecond)
}

func assertNativeMediaRestarted(t *testing.T, owner *pgx.Conn, job string) {
	t.Helper()

	var recovered bool

	err := owner.QueryRow(t.Context(), `SELECT job.attempt_count = 2
	    AND EXISTS (SELECT 1 FROM public.job_attempts WHERE job_id=job.id AND attempt_number=1 AND error_class=1)
	    AND EXISTS (SELECT 1 FROM public.job_attempts WHERE job_id=job.id AND attempt_number=2 AND outcome=3)
	    AND (SELECT count(*) FROM public.media_upload_completions) = 1
	    AND (SELECT count(*) FROM public.media) = 1
	    AND EXISTS (SELECT 1 FROM public.media_upload_completions AS completion
	        JOIN public.media_translations AS text ON text.media_id = completion.media_id
	        JOIN public.media_translation_revisions AS revision ON revision.id = text.current_revision_id
	        WHERE text.locale = 'uk-UA' AND text.row_version = 1 AND text.alt_text = $2
	            AND text.description IS NULL AND text.caption = '' AND revision.alt_text = text.alt_text)
	    FROM public.jobs AS job WHERE job.id=$1`, job, fixtureMediaAlt).Scan(&recovered)
	require.NoError(t, err)
	require.True(t, recovered)
}

func TestNativeMediaWorkerReadinessRejectsMissingAndExcessGrants(t *testing.T) {
	t.Parallel()

	fixture := mediaCompletionFixture(t)
	ctx := t.Context()
	admin := fixture.database.connection
	role := pgx.Identifier{fixture.role}.Sanitize()
	probe := postgres.NewMediaWorkerReadiness(fixture.connection)
	require.NoError(t, probe.Ready(ctx))

	const action = "EXECUTE ON FUNCTION public.fail_media_verification(uuid,uuid,integer)"

	_, err := admin.Exec(ctx, "REVOKE "+action+" FROM "+role)
	require.NoError(t, err)
	require.Error(t, probe.Ready(ctx))
	_, err = admin.Exec(ctx, "GRANT "+action+" TO "+role)
	require.NoError(t, err)
	require.NoError(t, probe.Ready(ctx))

	_, err = admin.Exec(ctx, "GRANT SELECT (id) ON public.jobs TO "+role)
	require.NoError(t, err)
	require.Error(t, probe.Ready(ctx))
}
