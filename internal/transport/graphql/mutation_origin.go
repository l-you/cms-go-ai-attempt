package graphql

import (
	"context"
	"slices"

	gql "github.com/99designs/gqlgen/graphql"
	"github.com/vektah/gqlparser/v2/gqlerror"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/transport/authentication"
)

func allowsMutationOrigin(ctx context.Context, operation *gql.OperationContext, allowed []string) bool {
	origins := operation.Headers.Values("Origin")
	if len(origins) != 0 {
		return len(origins) == 1 && origins[0] != "" && slices.Contains(allowed, origins[0])
	}

	input, _ := ctx.Value(authenticationInputKey{}).(authentication.Input)

	return input.Credential.Valid() && input.Credential.Kind() == application.CredentialBearer
}

func originRefusal(ctx context.Context) gql.ResponseHandler {
	failure := protocolError("ORIGIN_FORBIDDEN")
	failure.Extensions["requestId"] = requestID(ctx)

	var response gql.Response

	response.Errors = gqlerror.List{failure}

	return gql.OneShot(&response)
}
