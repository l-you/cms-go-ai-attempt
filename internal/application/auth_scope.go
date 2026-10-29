package application

import (
	"context"

	"github.com/RevoTale/cms-go/internal/core/identity"
)

const maximumAuditRequestIDBytes = 64

// Authenticator resolves a CMS principal; AuthScope owns when and how often it is invoked.
type Authenticator interface {
	Authenticate(ctx context.Context, credential Credential) (Principal, error)
}

type authenticationCallback func(ctx context.Context) (Principal, error)

type authorizationCallback func(ctx context.Context, capability identity.Capability) (Principal, error)

// AuthScope binds callbacks to one bounded operation; it never caches authorization decisions.
type AuthScope struct {
	require authorizationCallback
}

// NewAuthScope captures the operation context only after its execution deadline is established.
func NewAuthScope(operation context.Context, service Authenticator, credential Credential, audit AuditContext) (
	*AuthScope, error,
) {
	if operation == nil || service == nil || audit.RequestID == "" || len(audit.RequestID) > maximumAuditRequestIDBytes {
		return nil, errAuthConfiguration
	}

	_, bounded := operation.Deadline()
	if !bounded {
		return nil, errAuthConfiguration
	}

	authenticate := newOperationAuthentication(operation, service, credential)

	return &AuthScope{require: newAuthorizationCallback(operation, authenticate, audit)}, nil
}

// Require rechecks each capability and permits callers to abandon their own wait independently.
func (scope *AuthScope) Require(ctx context.Context, capability identity.Capability) (Principal, error) {
	if scope == nil || scope.require == nil {
		return Principal{}, errAuthConfiguration
	}

	return scope.require(ctx, capability)
}

// String prevents accidental diagnostic formatting of request credentials.
func (*AuthScope) String() string { return "[request authentication]" }

// GoString also redacts Go-syntax formatting.
func (*AuthScope) GoString() string { return "[request authentication]" }

func newAuthorizationCallback(operation context.Context, authenticate authenticationCallback,
	audit AuditContext,
) authorizationCallback {
	return func(ctx context.Context, capability identity.Capability) (Principal, error) {
		err := authenticationCancellation(ctx, operation)
		if err != nil {
			return Principal{}, err
		}

		if capability.Public() {
			var public Principal

			public.audit = audit

			return public, nil
		}

		if !identity.Owner.Allows(capability) {
			return Principal{}, ErrForbidden
		}

		principal, err := authenticate(ctx)
		if err != nil {
			return Principal{}, err
		}

		if !principal.role.Allows(capability) {
			return Principal{}, ErrForbidden
		}

		principal.audit = audit

		return principal, nil
	}
}
