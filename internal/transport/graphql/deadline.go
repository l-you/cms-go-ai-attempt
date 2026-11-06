package graphql

import (
	"context"

	gql "github.com/99designs/gqlgen/graphql"
	"github.com/vektah/gqlparser/v2/ast"
)

func operationDeadline(options Options) gql.OperationMiddleware {
	return func(ctx context.Context, next gql.OperationHandler) gql.ResponseHandler {
		deadline := options.Limits.ReadTimeout

		operation := gql.GetOperationContext(ctx)
		if operation.Operation.Operation == ast.Mutation {
			if !allowsMutationOrigin(ctx, operation, options.AllowedOrigins) {
				return originRefusal(ctx)
			}

			deadline = options.Limits.WriteTimeout
		}

		return func(context.Context) *gql.Response {
			bounded, cancel := context.WithTimeout(ctx, deadline)
			defer cancel()

			bounded = bindOperationAuthentication(bounded, options)

			return next(bounded)(bounded)
		}
	}
}
