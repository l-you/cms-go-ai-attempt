package transport

import (
	"errors"
	"io"
	"io/fs"
	"net/http"
	"path"
	"strconv"
	"strings"
	"time"
)

const adminPrefix = "/admin"

var errAdminBundle = errors.New("invalid static admin bundle")

// StaticAdmin serves only the entries declared in a verified, read-only admin export.
type StaticAdmin struct {
	bundle  fs.FS
	entries map[string]adminEntry
	missing adminEntry
}

type adminEntry struct {
	file  string
	cache string
	mime  string
	csp   string
	etag  string
}

// NewStaticAdmin validates the bundle before an API can open its listener.
func NewStaticAdmin(bundle fs.FS, uploadOrigin, downloadOrigin string) (*StaticAdmin, error) {
	policy, err := adminMediaPolicy(uploadOrigin, downloadOrigin)
	if err != nil {
		return nil, err
	}

	entries, err := loadAdminEntries(bundle)
	if err != nil {
		return nil, err
	}

	for route, entry := range entries {
		if entry.csp != "" {
			entry.csp += policy
			entries[route] = entry
		}
	}

	missing := entries["/404/"]
	delete(entries, "/404/")

	return &StaticAdmin{bundle: bundle, entries: entries, missing: missing}, nil
}

// ServeHTTP never delegates missing or malformed admin requests.
func (admin *StaticAdmin) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet && request.Method != http.MethodHead {
		writer.Header().Set("Cache-Control", "no-store")
		writer.Header().Set("Allow", "GET, HEAD")
		writer.WriteHeader(http.StatusMethodNotAllowed)

		return
	}

	if request.URL.Path == adminPrefix {
		writer.Header().Set("Cache-Control", "no-store")
		http.Redirect(writer, request, adminPrefix+"/", http.StatusPermanentRedirect)

		return
	}

	route := strings.TrimPrefix(request.URL.Path, adminPrefix)

	entry, found := admin.entries[route]
	if found {
		admin.serveEntry(writer, request, entry, http.StatusOK)

		return
	}

	if admin.missing.file != "" && !strings.HasPrefix(route, "/_next/") && path.Ext(route) == "" {
		admin.serveEntry(writer, request, admin.missing, http.StatusNotFound)

		return
	}

	rejectRoute(writer, request)
}

func (admin *StaticAdmin) serveEntry(
	writer http.ResponseWriter, request *http.Request, entry adminEntry, status int,
) {
	file, err := admin.bundle.Open(entry.file)
	if err != nil {
		rejectRoute(writer, request)

		return
	}

	defer func() { _ = file.Close() }()

	content, seekable := file.(io.ReadSeeker)
	if !seekable {
		rejectRoute(writer, request)

		return
	}

	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() {
		rejectRoute(writer, request)

		return
	}

	header := writer.Header()
	header.Set("Cache-Control", entry.cache)
	header.Set("Content-Type", entry.mime)
	header.Set("X-Content-Type-Options", "nosniff")
	header.Set("ETag", entry.etag)

	if entry.csp != "" {
		header.Set("Content-Security-Policy", entry.csp)
	}

	if status == http.StatusNotFound {
		header.Del("ETag")
		header.Set("Cache-Control", "no-store")
		header.Set("Content-Length", strconv.FormatInt(info.Size(), 10))
		writer.WriteHeader(status)

		if request.Method == http.MethodGet {
			_, _ = io.CopyN(writer, content, info.Size())
		}

		return
	}

	http.ServeContent(writer, request, path.Base(entry.file), time.Time{}, content)
}
