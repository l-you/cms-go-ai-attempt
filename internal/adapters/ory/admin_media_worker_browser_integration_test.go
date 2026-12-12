//go:build integration && adminbrowser && s3integration

package ory_test

import (
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/testfixture/processcoverage"

	"github.com/RevoTale/cms-go/internal/testfixture/rustfs"
)

func startBrowserMediaWorker(t *testing.T, fixture *oryFixture, storage rustfs.Fixture) {
	t.Helper()

	admin := fixture.database.admin
	role, password := createFixtureRole(t, admin, "browser_media_")
	template, err := os.ReadFile("../../../db/roles/media-worker.sql")
	require.NoError(t, err)

	statement := strings.ReplaceAll(string(template), `:"worker_role"`, pgx.Identifier{role}.Sanitize())
	unlock := fixtureCatalogLock(t.Context(), t, admin)
	_, err = admin.Exec(t.Context(), statement)

	unlock()
	require.NoError(t, err)

	address := fixtureDatabaseURL(t, admin.Config().ConnString(), admin.Config().Database, role, password)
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

	t.Cleanup(func() {
		_ = command.Process.Kill()
		_ = command.Wait()
	})
}
