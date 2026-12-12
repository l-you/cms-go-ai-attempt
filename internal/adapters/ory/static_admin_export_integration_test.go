//go:build integration && adminexport

package ory_test

import (
	"bytes"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStaticAdminExecutableServesNextExport(t *testing.T) {
	t.Parallel()

	const export = "../../../admin/out"

	bundle, err := filepath.Abs(export)
	require.NoError(t, err)

	html, err := os.ReadFile(export + "/index.html")
	require.NoError(t, err)
	require.FileExists(t, filepath.Join(bundle, "cms-admin.json"))

	fixture := startOryFixture(t)
	endpoint, _ := startProvisionAPIProcess(t, fixture, "CMS_ADMIN_EXPORT_PATH="+bundle)

	page := fixture.response(t, endpoint+"/admin/")
	require.Equal(t, http.StatusOK, page.status)
	assert.Equal(t, html, page.body)
	assert.Contains(t, string(page.body), "Checking session")

	assetURL := regexp.MustCompile(`/admin/_next/static/[a-zA-Z0-9._/-]+\.js`).Find(page.body)
	require.NotEmpty(t, assetURL)
	asset := fixture.response(t, endpoint+string(assetURL))
	assert.Equal(t, http.StatusOK, asset.status)
	assert.NotEmpty(t, asset.body)

	missingHTML, err := os.ReadFile(export + "/404/index.html")
	require.NoError(t, err)
	missing := fixture.response(t, endpoint+"/admin/unknown/")
	require.Equal(t, http.StatusNotFound, missing.status)
	assert.True(t, bytes.Equal(missingHTML, missing.body), "expected the exported 404 HTML")

	manifest := fixture.response(t, endpoint+"/admin/cms-admin.json")
	assert.Equal(t, http.StatusNotFound, manifest.status)
	assert.False(t, bytes.Equal(missingHTML, manifest.body), "expected a plain 404 for the manifest")
}
