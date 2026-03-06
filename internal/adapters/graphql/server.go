package graphql

import (
	"net/http"

	gqlhandler "github.com/99designs/gqlgen/graphql/handler"
	appgraphql "github.com/RevoTale/go-cms-rewrite/internal/graphql"
	coregraphql "github.com/RevoTale/humming-cms/runtime/graphql"
)

type server struct {
	handler http.Handler
}

func NewServer(resolver *appgraphql.Resolver) coregraphql.Service {
	executable := appgraphql.NewExecutableSchema(appgraphql.Config{
		Resolvers: resolver,
	})
	return server{
		handler: gqlhandler.NewDefaultServer(executable),
	}
}

func (s server) Handler() http.Handler {
	return s.handler
}
