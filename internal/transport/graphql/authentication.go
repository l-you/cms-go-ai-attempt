package graphql

import (
	"context"
	"fmt"
	"net/http"
	"net/netip"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identity"
	"github.com/RevoTale/cms-go/internal/transport/authentication"
)

type authenticationInputKey struct{}
type operationAuthorizationKey struct{}

type operationAuthorization struct {
	scope     *authentication.Scope
	failure   error
	peer      netip.Addr
	jobBudget JobBudget
}

func captureAuthentication(request *http.Request) *http.Request {
	input := authentication.ReadInput(request)
	ctx := context.WithValue(request.Context(), authenticationInputKey{}, input)

	return request.WithContext(ctx)
}

func bindOperationAuthentication(ctx context.Context, options Options) context.Context {
	input, _ := ctx.Value(authenticationInputKey{}).(authentication.Input)
	scope, err := authentication.NewScope(ctx, options.Auth, input, options.SessionBudget)

	return context.WithValue(ctx, operationAuthorizationKey{}, &operationAuthorization{
		scope: scope, failure: err, peer: input.Peer, jobBudget: options.JobBudget,
	})
}

func currentAuthorization(ctx context.Context) *operationAuthorization {
	authorization, _ := ctx.Value(operationAuthorizationKey{}).(*operationAuthorization)

	return authorization
}

func (authorization *operationAuthorization) Require(ctx context.Context, capability identity.Capability) (
	application.Principal, error,
) {
	if authorization == nil {
		return application.Principal{}, fmt.Errorf("operation authentication: %w",
			application.ErrAuthenticationUnavailable)
	}

	if authorization.failure != nil {
		return application.Principal{}, fmt.Errorf("operation authentication: %w",
			application.AuthenticationUnavailable(authorization.failure))
	}

	principal, err := authorization.scope.Require(ctx, capability)
	if err != nil {
		return principal, fmt.Errorf("operation authorization: %w", err)
	}

	return principal, nil
}

func (*operationAuthorization) String() string { return "[operation authorization]" }

func (*operationAuthorization) GoString() string { return "[operation authorization]" }
