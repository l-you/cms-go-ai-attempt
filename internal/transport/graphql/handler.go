// Package graphql adapts schema-first GraphQL requests to application use cases.
package graphql

import (
	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/transport"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/transport/graphql/generated"
)

// NewHandler composes only POST transport; production budget/lifecycle gates precede API exposure.
func NewHandler(locales *application.Locales) *handler.Server {
	var configuration generated.Config

	configuration.Resolvers = &resolver{locales: locales}
	server := handler.New(generated.NewExecutableSchema(configuration))
	server.AddTransport(transport.POST{ResponseHeaders: nil, UseGrapQLResponseJsonByDefault: true})

	return server
}
