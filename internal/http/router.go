package http

import (
	stdhttp "net/http"

	core "github.com/RevoTale/humming-cms/runtime"
)

func NewRouter(registry core.Registry) stdhttp.Handler {
	mux := stdhttp.NewServeMux()

	mux.Handle("/api/graphql", registry.GraphQL.Handler())
	mux.Handle("/admin/", stdhttp.StripPrefix("/admin", registry.StaticFiles.Handler()))
	mux.HandleFunc("/healthz", func(w stdhttp.ResponseWriter, _ *stdhttp.Request) {
		w.WriteHeader(stdhttp.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	return mux
}
