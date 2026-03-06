package httpstatic

import (
	"embed"
	"io/fs"
	"net/http"

	corehttpstatic "github.com/RevoTale/humming-cms/runtime/httpstatic"
)

//go:embed all:admin
var adminFS embed.FS

type static struct{}

func New() corehttpstatic.Service {
	return static{}
}

func (static) AdminFileSystem() fs.FS {
	sub, err := fs.Sub(adminFS, "admin")
	if err != nil {
		return adminFS
	}
	return sub
}

func (s static) Handler() http.Handler {
	return http.FileServer(http.FS(s.AdminFileSystem()))
}
