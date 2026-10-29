package authentication

import (
	"context"
	"errors"
	"fmt"
	"net/netip"
	"time"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identity"
)

// SessionBudget consumes the shared session-read quota using only trusted peer and process time.
type SessionBudget func(peer netip.Addr, now time.Time) bool

// Input contains parsed opaque credentials, actual socket peer and trusted request correlation.
type Input struct {
	Credential application.Credential
	Peer       netip.Addr
	Audit      application.AuditContext
}

// ErrSessionQuota denotes a bounded transport rejection before private authentication.
var ErrSessionQuota = errors.New("session lookup quota exceeded")

var errScopeConfiguration = errors.New("invalid request authentication configuration")

// Scope delegates capability ordering, cancellation and authentication coalescing to the application.
type Scope struct {
	authorization *application.AuthScope
}

// NewScope binds one already bounded operation without performing provider or storage I/O.
func NewScope(operation context.Context, service *application.Auth, input Input, budget SessionBudget) (*Scope, error) {
	if service == nil || budget == nil || !input.Peer.IsValid() {
		return nil, errScopeConfiguration
	}

	authenticator := &requestAuthenticator{service: service, peer: input.Peer, budget: budget}

	scope, err := application.NewAuthScope(operation, authenticator, input.Credential, input.Audit)
	if err != nil {
		return nil, fmt.Errorf("bind request authentication: %w", err)
	}

	return &Scope{authorization: scope}, nil
}

// Require delegates every capability check; quota runs only when application authentication starts.
func (scope *Scope) Require(ctx context.Context, capability identity.Capability) (application.Principal, error) {
	if scope == nil || scope.authorization == nil {
		return application.Principal{}, fmt.Errorf("request authorization: %w",
			application.AuthenticationUnavailable(errScopeConfiguration))
	}

	principal, err := scope.authorization.Require(ctx, capability)
	if err != nil {
		return principal, fmt.Errorf("request authorization: %w", err)
	}

	return principal, nil
}

type requestAuthenticator struct {
	service *application.Auth
	peer    netip.Addr
	budget  SessionBudget
}

func (authenticator *requestAuthenticator) Authenticate(ctx context.Context, credential application.Credential) (
	application.Principal, error,
) {
	err := ctx.Err()
	if err != nil {
		return application.Principal{}, fmt.Errorf("request authentication canceled: %w", err)
	}

	if !authenticator.budget(authenticator.peer, time.Now()) {
		return application.Principal{}, ErrSessionQuota
	}

	principal, err := authenticator.service.Authenticate(ctx, credential)
	if err != nil {
		return principal, fmt.Errorf("admitted authentication: %w", err)
	}

	return principal, nil
}

// String keeps request authentication state out of ordinary diagnostics.
func (*Scope) String() string { return "[request authorization]" }

// GoString also redacts Go-syntax formatting.
func (*Scope) GoString() string { return "[request authorization]" }
