package graphql

import (
	"context"

	gql "github.com/99designs/gqlgen/graphql"
	"github.com/vektah/gqlparser/v2/ast"

	"github.com/RevoTale/cms-go/internal/config"
)

func operationDeadline(limits config.Limits) gql.OperationMiddleware {
	return func(ctx context.Context, next gql.OperationHandler) gql.ResponseHandler {
		deadline := limits.ReadTimeout
		if gql.GetOperationContext(ctx).Operation.Operation == ast.Mutation {
			deadline = limits.WriteTimeout
		}

		return func(context.Context) *gql.Response {
			bounded, cancel := context.WithTimeout(ctx, deadline)
			defer cancel()

			return next(bounded)(bounded)
		}
	}
}
