package application

import (
	"context"
	"errors"

	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/identity"
)

// VerifiedIdentity contains only validated identity facts from a successful provider session check.
type VerifiedIdentity struct {
	ID    identifier.ID
	Email identity.Email
}

// SessionVerifier verifies a credential against the public provider endpoint with bounded I/O.
type SessionVerifier interface {
	Verify(ctx context.Context, credential Credential) (VerifiedIdentity, error)
}

// UserStore resolves local authority independently of provider traits.
type UserStore interface {
	Find(ctx context.Context, identityID identifier.ID) (identity.User, bool, error)
}

// Auth verifies each request without any cross-request credential or authority cache.
type Auth struct {
	sessions SessionVerifier
	users    UserStore
}

// NewAuth requires explicit provider and local-mapping ports.
func NewAuth(sessions SessionVerifier, users UserStore) (*Auth, error) {
	if sessions == nil || users == nil {
		return nil, errAuthConfiguration
	}

	return &Auth{sessions: sessions, users: users}, nil
}

// Authenticate accepts only a verified provider identity and active matching local authority.
func (service *Auth) Authenticate(ctx context.Context, credential Credential) (Principal, error) {
	err := ctx.Err()
	if err != nil {
		return Principal{}, AuthenticationUnavailable(err)
	}

	if !credential.Valid() {
		return Principal{}, ErrUnauthenticated
	}

	verified, err := service.sessions.Verify(ctx, credential)
	if err != nil {
		if errors.Is(err, ErrUnauthenticated) {
			return Principal{}, ErrUnauthenticated
		}

		return Principal{}, AuthenticationUnavailable(err)
	}

	if !verified.ID.Valid() || !verified.Email.Valid() {
		return Principal{}, ErrUnauthenticated
	}

	return service.mappedPrincipal(ctx, verified)
}

func (service *Auth) mappedPrincipal(ctx context.Context, verified VerifiedIdentity) (Principal, error) {
	user, found, err := service.users.Find(ctx, verified.ID)
	if err != nil {
		return Principal{}, AuthenticationUnavailable(err)
	}

	if !found || !user.Active() || user.IdentityID() != verified.ID {
		return Principal{}, ErrUnauthenticated
	}

	return Principal{id: user.ID(), role: user.Role(), audit: AuditContext{RequestID: ""}}, nil
}
