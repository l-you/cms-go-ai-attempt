//go:build integration

package ory_test

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/testfixture/processcoverage"
)

func TestStaticAdminExecutableServesConfiguredBundle(t *testing.T) {
	t.Parallel()

	const html = "<!doctype html><title>RevoTale CMS fixture</title>"

	bundle := t.TempDir()
	assetDirectory := filepath.Join(bundle, "_next", "static")
	require.NoError(t, os.MkdirAll(assetDirectory, 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(assetDirectory, "fixture.js"), []byte("0;"), fixturePermissions))
	require.NoError(t, os.WriteFile(filepath.Join(bundle, "index.html"), []byte(html), fixturePermissions))

	digest := sha256.Sum256([]byte(html))
	manifest := fmt.Sprintf(`{"pages":{"/":{"sha256":"%x","scripts":[]}}`+
		`,"assets":[{"file":"_next/static/fixture.js","sha256":"%x"}]}`,
		digest, sha256.Sum256([]byte("0;")))
	require.NoError(t, os.WriteFile(filepath.Join(bundle, "cms-admin.json"), []byte(manifest), fixturePermissions))

	fixture := startOryFixture(t)

	const storageOrigin = "https://objects.example.test:9443"

	endpoint, _ := startProvisionAPIProcess(t, fixture, "CMS_ADMIN_EXPORT_PATH="+bundle,
		"CMS_MEDIA_S3_ENDPOINT="+storageOrigin, "CMS_MEDIA_S3_BUCKET=browser-test",
		"CMS_MEDIA_S3_REGION=us-east-1", "CMS_MEDIA_S3_ACCESS_KEY_ID="+rand.Text(),
		"CMS_MEDIA_S3_SECRET_ACCESS_KEY="+rand.Text(),
		"CMS_MEDIA_DOWNLOAD_S3_ENDPOINT=https://images.example.test:9443",
		"CMS_MEDIA_DOWNLOAD_S3_BUCKET=browser-final", "CMS_MEDIA_DOWNLOAD_S3_REGION=us-east-1",
		"CMS_MEDIA_DOWNLOAD_S3_ACCESS_KEY_ID="+rand.Text(),
		"CMS_MEDIA_DOWNLOAD_S3_SECRET_ACCESS_KEY="+rand.Text())
	assertStaticAdminUploadPolicy(t, endpoint, storageOrigin)
	reply := fixture.response(t, endpoint+"/admin/")
	assert.Equal(t, http.StatusOK, reply.status)
	assert.Equal(t, html, string(reply.body))
	assert.Equal(t, http.StatusNotFound, fixture.response(t, endpoint+"/admin/cms-admin.json").status)
	assert.Equal(t, http.StatusOK, fixture.response(t, endpoint+"/health/ready").status)
}

func TestStaticAdminExecutableRejectsIncompleteBundleBeforeListen(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), fixtureStartupTimeout)
	defer cancel()

	command := exec.CommandContext(ctx, "../../../bin/cms-api")
	command.Env = []string{
		"CMS_ENV=test", "CMS_LISTEN=127.0.0.1:1", "CMS_DATABASE_URL=postgres://127.0.0.1:1/cms",
		"CMS_ALLOWED_ORIGINS=http://127.0.0.1:8080", "CMS_PUBLIC_ORIGIN=http://127.0.0.1:8080",
		"CMS_ORY_PUBLIC_ORIGIN=http://127.0.0.1:1", "CMS_ADMIN_EXPORT_PATH=" + t.TempDir(),
	}

	require.NoError(t, processcoverage.Configure(command, "../../..", os.Getenv("CMS_TEST_COVERAGE_DIR")))

	output, err := command.CombinedOutput()
	require.Error(t, err)
	assert.Contains(t, string(output), "invalid static admin bundle")
	assert.NotContains(t, string(output), "api.listening")
}
