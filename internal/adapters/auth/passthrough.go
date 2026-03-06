package auth

import (
	"context"

	coreauth "github.com/RevoTale/humming-cms/runtime/auth"
)

type passthrough struct{}

func NewPassthrough() coreauth.Service {
	return passthrough{}
}

func (passthrough) VerifyAccessToken(context.Context, string) (*coreauth.Claims, error) {
	return &coreauth.Claims{Subject: "local-admin", Scopes: []string{"admin"}}, nil
}

func (passthrough) IdentityProviderName() string {
	return "ory-kratos+hydra (placeholder)"
}
