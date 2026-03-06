package graphql

import (
	"net/http"

	coregraphql "github.com/RevoTale/humming-cms/runtime/graphql"
)

type staticHandler struct{}

func NewStatic() coregraphql.Service {
	return staticHandler{}
}

func (staticHandler) Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotImplemented)
		_, _ = w.Write([]byte(`{"error":"gqlgen resolver wiring pending"}`))
	})
}
