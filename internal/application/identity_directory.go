package application

import (
	"context"
	"errors"

	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/identity"
)

var (
	// ErrIdentityCommandConflict signals a provider uniqueness conflict without revealing traits.
	ErrIdentityCommandConflict = errors.New("identity command conflicts with existing identity")
	// ErrIdentityAdministrationUnavailable fails closed when provider facts cannot be verified.
	ErrIdentityAdministrationUnavailable = errors.New("identity administration unavailable")
)

// IdentityDirectory is private worker/importer I/O; CMS roles are never identity traits.
type IdentityDirectory interface {
	Find(ctx context.Context, commandID identifier.ID, email identity.Email) (identifier.ID, bool, error)
	Create(ctx context.Context, commandID identifier.ID, email identity.Email) (identifier.ID, error)
	Deactivate(ctx context.Context, identityID identifier.ID) (bool, error)
}

type identityAdministrationError struct{ cause error }

// IdentityAdministrationUnavailable retains cause classification while redacting diagnostics.
func IdentityAdministrationUnavailable(cause error) error {
	return identityAdministrationError{cause: cause}
}

func (identityAdministrationError) Error() string {
	return ErrIdentityAdministrationUnavailable.Error()
}
func (identityAdministrationError) GoString() string {
	return ErrIdentityAdministrationUnavailable.Error()
}
func (failure identityAdministrationError) Unwrap() error { return failure.cause }
func (identityAdministrationError) Is(target error) bool {
	return target == ErrIdentityAdministrationUnavailable
}
