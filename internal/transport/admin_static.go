package transport

import (
	"errors"
	"io"
	"io/fs"
	"net/http"
	"path"
	"strings"
	"time"
)

const adminPrefix = "/admin"

var errAdminBundle = errors.New("invalid static admin bundle")

// StaticAdmin serves only the entries declared in a verified, read-only admin export.
type StaticAdmin struct {
	bundle  fs.FS
	entries map[string]adminEntry
}

type adminEntry struct {
	file  string
	cache string
	mime  string
	csp   string
	etag  string
}

// NewStaticAdmin validates the bundle before an API can open its listener.
func NewStaticAdmin(bundle fs.FS) (*StaticAdmin, error) {
	entries, err := loadAdminEntries(bundle)
	if err != nil {
		return nil, err
	}

	return &StaticAdmin{bundle: bundle, entries: entries}, nil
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

	entry, found := admin.entries[strings.TrimPrefix(request.URL.Path, adminPrefix)]
	if !found {
		rejectRoute(writer, request)

		return
	}

	admin.serveEntry(writer, request, entry)
}

func (admin *StaticAdmin) serveEntry(writer http.ResponseWriter, request *http.Request, entry adminEntry) {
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

	http.ServeContent(writer, request, path.Base(entry.file), time.Time{}, content)
}
