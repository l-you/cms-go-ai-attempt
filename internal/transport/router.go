package transport

import (
	"errors"
	"net/http"
	"net/url"
	"path"
	"strings"

	"github.com/RevoTale/cms-go/internal/transport/authproxy"
)

var errRouterConfiguration = errors.New("invalid API router configuration")

// Router dispatches only exact API paths without ServeMux cleaning or redirecting untrusted paths.
type Router struct {
	graphql http.Handler
	auth    http.Handler
	health  http.Handler
	admin   *StaticAdmin
}

// NewRouter requires all owned entrypoints before runtime mounting.
func NewRouter(graphql, auth, health http.Handler) (*Router, error) {
	return NewRouterWithAdmin(graphql, auth, health, nil)
}

// NewRouterWithAdmin also mounts a validated static admin when present.
func NewRouterWithAdmin(graphql, auth, health http.Handler, admin *StaticAdmin) (*Router, error) {
	if graphql == nil || auth == nil || health == nil {
		return nil, errRouterConfiguration
	}

	return &Router{graphql: graphql, auth: auth, health: health, admin: admin}, nil
}

// ServeHTTP rejects alternate raw spellings before any authenticated endpoint is reached.
func (router *Router) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	location := request.URL.Path

	adminPath := location == adminPrefix || strings.HasPrefix(location, adminPrefix+"/")
	if !canonicalRoute(request.URL, adminPath) {
		rejectRoute(writer, request)

		return
	}

	if adminPath && router.admin != nil {
		router.admin.ServeHTTP(writer, request)

		return
	}

	switch location {
	case "/graphql":
		router.graphql.ServeHTTP(writer, request)
	case "/health/live", "/health/ready":
		router.health.ServeHTTP(writer, request)
	default:
		_, allowed := authproxy.Classify(request.Method, request.URL.Path)
		if allowed {
			router.auth.ServeHTTP(writer, request)

			return
		}

		rejectRoute(writer, request)
	}
}

func canonicalRoute(target *url.URL, adminPath bool) bool {
	clean := target.Path
	if adminPath {
		clean = strings.TrimSuffix(clean, "/")
	}

	return !target.IsAbs() && target.Opaque == "" && target.RawPath == "" &&
		target.EscapedPath() == target.Path && path.Clean(clean) == clean
}

func rejectRoute(writer http.ResponseWriter, request *http.Request) {
	if request.ContentLength != 0 || len(request.TransferEncoding) > 0 {
		writer.Header().Set("Connection", "close")
	}

	writer.Header().Set("Cache-Control", "no-store")
	http.NotFound(writer, request)
}
