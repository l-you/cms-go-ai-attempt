package transport_test

import (
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"io/fs"

	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/transport"
)

const adminHome = "/admin/"
const uncachedAdmin = "no-store"
const revalidatedAdmin = "no-cache"

const exportedHTML = "<!doctype html><title>CMS</title><script>globalThis.ready=true</script>"

func staticFixtureFile(body string) *fstest.MapFile {
	return &fstest.MapFile{Data: []byte(body), Mode: 0o444, ModTime: time.Time{}, Sys: nil}
}

func exportedAdmin() fstest.MapFS {
	page := sha256.Sum256([]byte(exportedHTML))
	script := sha256.Sum256([]byte("globalThis.ready=true"))
	manifest := fmt.Sprintf(
		`{"pages":{"/":{"sha256":"%x","scripts":[%q]}}`+
			`,"assets":[{"file":"_next/static/chunks/app.15d7ddd121c6.js","sha256":"%x"},`+
			`{"file":"_next/static/build.js","sha256":"%x"}]}`,
		page, base64.StdEncoding.EncodeToString(script[:]), script, sha256.Sum256([]byte("0;")))

	return fstest.MapFS{
		"cms-admin.json": staticFixtureFile(manifest),
		"index.html":     staticFixtureFile(exportedHTML),
		"_next/static/chunks/app.15d7ddd121c6.js": staticFixtureFile("globalThis.ready=true"),
		"_next/static/build.js":                   staticFixtureFile("0;"),
		"internal.txt":                            staticFixtureFile("must not serve"),
	}
}

func TestStaticAdminRouteUsesOnlyManifestEntries(t *testing.T) {
	t.Parallel()

	admin, err := transport.NewStaticAdmin(exportedAdmin(), "", "")
	require.NoError(t, err)

	other := http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		writer.WriteHeader(http.StatusAccepted)
	})
	router, err := transport.NewRouterWithAdmin(other, other, other, admin)
	require.NoError(t, err)

	for _, item := range []struct {
		method, path, cache string
		status              int
	}{
		{http.MethodGet, adminHome, revalidatedAdmin, http.StatusOK},
		{http.MethodHead, "/admin/?locale=uk", revalidatedAdmin, http.StatusOK},
		{http.MethodGet, "/admin/_next/static/chunks/app.15d7ddd121c6.js", "public, max-age=31536000, immutable", 200},
		{http.MethodGet, "/admin/_next/static/build.js", revalidatedAdmin, http.StatusOK},
		{http.MethodGet, "/admin", uncachedAdmin, http.StatusPermanentRedirect},
		{http.MethodGet, "/admin/cms-admin.json", uncachedAdmin, 404},
		{http.MethodGet, "/admin/internal.txt", uncachedAdmin, 404},
		{http.MethodGet, "/admin/_next/static/", uncachedAdmin, 404},
		{http.MethodGet, "/admin/%2e%2e/graphql", uncachedAdmin, 404},
		{http.MethodGet, "/admin//", uncachedAdmin, 404},
		{http.MethodPost, adminHome, uncachedAdmin, 405},
		{http.MethodGet, "/health/live", "", http.StatusAccepted},
		{http.MethodPost, "/graphql", "", http.StatusAccepted},
	} {
		t.Run(item.method+" "+item.path, func(t *testing.T) {
			t.Parallel()

			response := httptest.NewRecorder()
			router.ServeHTTP(response, httptest.NewRequestWithContext(t.Context(), item.method, item.path, nil))
			assert.Equal(t, item.status, response.Code)
			assert.Equal(t, item.cache, response.Header().Get("Cache-Control"))

			if response.Code == http.StatusPermanentRedirect {
				assert.Equal(t, adminHome, response.Header().Get("Location"))
			}

			if item.method == http.MethodHead {
				assert.Empty(t, response.Body.String())
			}

			if item.path == adminHome && item.method == http.MethodGet {
				assert.Equal(t, exportedHTML, response.Body.String())
				csp := response.Header().Get("Content-Security-Policy")
				hash := sha256.Sum256([]byte("globalThis.ready=true"))
				assert.Contains(t, csp, "'sha256-"+base64.StdEncoding.EncodeToString(hash[:])+"'")
				assert.NotContains(t, csp, "unsafe-inline")
			}
		})
	}
}

func TestStaticAdminRejectsIncompleteOrChangedBundle(t *testing.T) {
	t.Parallel()

	for _, change := range []func(fstest.MapFS){
		func(bundle fstest.MapFS) { delete(bundle, "cms-admin.json") },
		func(bundle fstest.MapFS) {
			entry := bundle["cms-admin.json"]
			entry.Data = []byte(strings.ReplaceAll(string(entry.Data), `"scripts":[`, `"scripts":["unsafe-inline",`))
		},
		func(bundle fstest.MapFS) { delete(bundle, "_next/static/chunks/app.15d7ddd121c6.js") },
		func(bundle fstest.MapFS) { bundle["_next/static/build.js"].Data = []byte("changed") },
		func(bundle fstest.MapFS) { bundle["cms-admin.json"].Mode = fs.ModeNamedPipe },
		func(bundle fstest.MapFS) { bundle["index.html"] = staticFixtureFile("changed") },
		func(bundle fstest.MapFS) {
			entry := bundle["cms-admin.json"]
			entry.Data = []byte(strings.ReplaceAll(string(entry.Data), "_next/static/chunks", "../hidden"))
		},
	} {
		bundle := exportedAdmin()
		change(bundle)
		_, err := transport.NewStaticAdmin(bundle, "", "")
		require.Error(t, err)
	}
}

func TestStaticAdminRevalidatesByContentDigest(t *testing.T) {
	t.Parallel()

	bundle := exportedAdmin()
	bundle["index.html"].ModTime = time.Unix(1_700_000_000, 0)
	admin, err := transport.NewStaticAdmin(bundle, "", "")
	require.NoError(t, err)

	request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, adminHome, nil)
	request.Header.Set("If-Modified-Since", bundle["index.html"].ModTime.UTC().Format(http.TimeFormat))

	response := httptest.NewRecorder()
	admin.ServeHTTP(response, request)
	require.Equal(t, http.StatusOK, response.Code)
	etag := response.Header().Get("ETag")
	require.NotEmpty(t, etag)

	request = httptest.NewRequestWithContext(t.Context(), http.MethodGet, adminHome, nil)
	request.Header.Set("If-None-Match", etag)

	response = httptest.NewRecorder()
	admin.ServeHTTP(response, request)
	assert.Equal(t, http.StatusNotModified, response.Code)
	assert.Empty(t, response.Body.String())
}
