package transport

import (
	"errors"
	"net/http"
	"path"

	"github.com/RevoTale/cms-go/internal/transport/authproxy"
)

var errRouterConfiguration = errors.New("invalid API router configuration")

// Router dispatches only exact API paths without ServeMux cleaning or redirecting untrusted paths.
type Router struct {
	graphql http.Handler
	auth    http.Handler
	health  http.Handler
}

// NewRouter requires all owned entrypoints before runtime mounting.
func NewRouter(graphql, auth, health http.Handler) (*Router, error) {
	if graphql == nil || auth == nil || health == nil {
		return nil, errRouterConfiguration
	}

	return &Router{graphql: graphql, auth: auth, health: health}, nil
}

// ServeHTTP rejects alternate raw spellings before any authenticated endpoint is reached.
func (router *Router) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	if request.URL.IsAbs() || request.URL.Opaque != "" || request.URL.RawPath != "" ||
		request.URL.EscapedPath() != request.URL.Path || path.Clean(request.URL.Path) != request.URL.Path {
		rejectRoute(writer, request)

		return
	}

	switch request.URL.Path {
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

func rejectRoute(writer http.ResponseWriter, request *http.Request) {
	if request.ContentLength != 0 || len(request.TransferEncoding) > 0 {
		writer.Header().Set("Connection", "close")
	}

	writer.Header().Set("Cache-Control", "no-store")
	http.NotFound(writer, request)
}
