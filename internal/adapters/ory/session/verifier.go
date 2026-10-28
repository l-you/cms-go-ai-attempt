// Package session verifies credentials using only Ory's public session endpoint.
package session

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"time"

	"github.com/RevoTale/cms-go/internal/application"
)

const (
	maximumResponseBytes = 64 * 1024
	maximumConnections   = 20
	maximumTimeout       = 5 * time.Second
)

var (
	errConfiguration = errors.New("invalid Ory session client configuration")
	errProvider      = errors.New("invalid Ory session provider response")
)

// Verifier owns a bounded public HTTP client and never receives private Admin configuration.
type Verifier struct {
	address   string
	timeout   time.Duration
	client    *http.Client
	transport *http.Transport
}

// NewVerifier accepts a public HTTP(S) origin and a positive timeout of at most five seconds.
func NewVerifier(address string, timeout time.Duration) (*Verifier, error) {
	parsed, err := url.Parse(address)
	if err != nil || timeout <= 0 || timeout > maximumTimeout {
		return nil, errConfiguration
	}

	if !validOrigin(parsed) {
		return nil, errConfiguration
	}

	var dialer net.Dialer

	dialer.Timeout = timeout

	var transport http.Transport

	transport.DialContext = dialer.DialContext
	transport.MaxConnsPerHost = maximumConnections
	transport.MaxIdleConns = maximumConnections
	transport.MaxIdleConnsPerHost = maximumConnections
	transport.IdleConnTimeout = time.Minute
	transport.TLSHandshakeTimeout = timeout
	transport.ResponseHeaderTimeout = timeout
	transport.MaxResponseHeaderBytes = maximumResponseBytes

	var client http.Client

	client.Transport = &transport
	client.Timeout = timeout
	client.CheckRedirect = rejectRedirect

	return &Verifier{
		address: parsed.Scheme + "://" + parsed.Host + "/sessions/whoami",
		timeout: timeout, client: &client, transport: &transport,
	}, nil
}

func rejectRedirect(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse }

// CloseIdleConnections releases pooled sockets during application shutdown.
func (verifier *Verifier) CloseIdleConnections() { verifier.transport.CloseIdleConnections() }

// Verify sends one credential and returns only strict identity facts from an active session.
func (verifier *Verifier) Verify(
	ctx context.Context, credential application.Credential,
) (application.VerifiedIdentity, error) {
	if !credential.Valid() {
		return application.VerifiedIdentity{}, application.ErrUnauthenticated
	}

	bounded, cancel := context.WithTimeout(ctx, verifier.timeout)
	defer cancel()

	request, err := http.NewRequestWithContext(bounded, http.MethodGet, verifier.address, nil)
	if err != nil {
		return application.VerifiedIdentity{}, unavailable(bounded)
	}

	request.Header.Set("Accept", "application/json")

	switch credential.Kind() {
	case application.CredentialBearer:
		request.Header.Set("Authorization", "Bearer "+credential.Value())
	case application.CredentialCookie:
		request.Header.Set("Cookie", "ory_kratos_session="+credential.Value())
	}

	response, err := verifier.client.Do(request)
	if err != nil {
		return application.VerifiedIdentity{}, unavailable(bounded)
	}

	actual, verifyErr := verifyResponse(bounded, response)

	closeErr := response.Body.Close()
	if closeErr != nil {
		return application.VerifiedIdentity{}, unavailable(bounded)
	}

	return actual, verifyErr
}

func verifyResponse(ctx context.Context, response *http.Response) (application.VerifiedIdentity, error) {
	if response.StatusCode == http.StatusUnauthorized || response.StatusCode == http.StatusForbidden {
		return application.VerifiedIdentity{}, application.ErrUnauthenticated
	}

	if response.StatusCode != http.StatusOK {
		return application.VerifiedIdentity{}, unavailable(ctx)
	}

	return decodeIdentity(ctx, response.Body)
}

func validOrigin(address *url.URL) bool {
	return address.Hostname() != "" && address.User == nil && address.Opaque == "" &&
		(address.Scheme == "http" || address.Scheme == "https") &&
		(address.Path == "" || address.Path == "/") &&
		address.RawQuery == "" && !address.ForceQuery && address.Fragment == ""
}

func unavailable(ctx context.Context) error {
	cause := ctx.Err()
	if cause == nil {
		cause = errProvider
	}

	return fmt.Errorf("verify Ory session: %w", application.AuthenticationUnavailable(cause))
}
