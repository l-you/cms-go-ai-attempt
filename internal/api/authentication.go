package api

import (
	"fmt"

	"github.com/RevoTale/cms-go/internal/adapters/ory/session"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/config"
	"github.com/RevoTale/cms-go/internal/transport/authproxy"
)

type authenticationResources struct {
	service  *application.Auth
	gateway  *authproxy.Handler
	verifier *session.Verifier
}

func composeAuthentication(configuration config.Authentication, users application.UserStore) (
	*authenticationResources, error,
) {
	verifier, err := session.NewVerifier(configuration.OryPublicOrigin, configuration.Timeout)
	if err != nil {
		return nil, fmt.Errorf("compose public Ory verifier: %w", err)
	}

	gateway, err := authproxy.NewHandler(authproxy.Options{
		UpstreamOrigin: configuration.OryPublicOrigin, PublicOrigin: configuration.PublicOrigin,
		Timeout: configuration.Timeout,
	})
	if err != nil {
		verifier.CloseIdleConnections()

		return nil, fmt.Errorf("compose public auth gateway: %w", err)
	}

	service, err := application.NewAuth(verifier, users)
	if err != nil {
		gateway.CloseIdleConnections()
		verifier.CloseIdleConnections()

		return nil, fmt.Errorf("compose CMS authentication: %w", err)
	}

	return &authenticationResources{service: service, gateway: gateway, verifier: verifier}, nil
}

func (resources *authenticationResources) close() {
	resources.gateway.CloseIdleConnections()
	resources.verifier.CloseIdleConnections()
}
