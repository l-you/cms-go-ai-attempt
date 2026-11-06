package application

import (
	"context"
	"errors"

	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/identity"
)

// AuthorityReceipt is the committed target and, for disablement, the private follow-up job.
type AuthorityReceipt struct {
	UserID identifier.ID
	JobID  identifier.ID
}

func (receipt AuthorityReceipt) matches(request identity.AuthorityChange) bool {
	if !receipt.UserID.IsV7() || receipt.UserID != request.TargetID() {
		return false
	}

	if request.Operation() == identity.DisableUser {
		return receipt.JobID.IsV7()
	}

	return receipt.JobID == (identifier.ID{})
}

// AuthorityTransaction holds the common authority guard and locks rows until commit.
type AuthorityTransaction interface {
	LockUser(ctx context.Context, user identifier.ID) (identity.User, bool, error)
	FindAuthorityReceipt(
		ctx context.Context, actor identifier.ID, request identity.AuthorityChange,
	) (AuthorityReceipt, bool, error)
	HasOtherActiveOwner(ctx context.Context, target identifier.ID) (bool, error)
	ApplyAuthorityChange(
		ctx context.Context, actor identifier.ID, audit AuditContext, target identity.User, request identity.AuthorityChange,
	) (AuthorityReceipt, error)
}

// AuthorityStore acquires the shared transaction guard before invoking the callback or locking users.
type AuthorityStore interface {
	TransactAuthority(ctx context.Context, work func(AuthorityTransaction) error) error
}

var (
	// ErrInvalidAuthorityChange identifies a malformed command.
	ErrInvalidAuthorityChange = errors.New("invalid authority change request")
	// ErrAuthorityUserNotFound identifies a missing local target.
	ErrAuthorityUserNotFound = errors.New("CMS user not found")
	// ErrAuthorityInactive identifies an inactive local target for a new command.
	ErrAuthorityInactive = errors.New("CMS user is inactive")
	// ErrAuthorityUnchanged identifies a new role command with the current role.
	ErrAuthorityUnchanged = errors.New("CMS user already has the requested role")
	// ErrLastActiveOwner protects the final persisted active OWNER mapping.
	ErrLastActiveOwner = errors.New("cannot remove the last active owner")
	// ErrAuthorityUnavailable redacts unexpected local authority failures.
	ErrAuthorityUnavailable   = errors.New("authority change unavailable")
	errAuthorityConfiguration = errors.New("invalid authority configuration or receipt")
)

// AuthorityManagement synchronously changes CMS authority under a shared transaction guard.
type AuthorityManagement struct{ store AuthorityStore }

// NewAuthorityManagement requires a transaction-owning storage port.
func NewAuthorityManagement(store AuthorityStore) (*AuthorityManagement, error) {
	if store == nil {
		return nil, errAuthorityConfiguration
	}

	return &AuthorityManagement{store: store}, nil
}

// Change checks fresh owner authority and returns a receipt after storage confirms commit.
func (service *AuthorityManagement) Change(
	ctx context.Context, authorization Authorization, request identity.AuthorityChange,
) (AuthorityReceipt, error) {
	err := validateAuthorityChange(ctx, service, authorization, request)
	if err != nil {
		return AuthorityReceipt{}, authorityFailure(err)
	}

	principal, err := authorization.Require(ctx, identity.ManageUsers)
	if err != nil {
		return AuthorityReceipt{}, authorityFailure(err)
	}

	err = validateOwnerPrincipal(principal)
	if err != nil {
		return AuthorityReceipt{}, authorityFailure(err)
	}

	var receipt AuthorityReceipt

	err = service.store.TransactAuthority(ctx, func(transaction AuthorityTransaction) error {
		var workError error

		receipt, workError = changeAuthority(ctx, transaction, principal, request)

		return workError
	})
	if err != nil {
		return AuthorityReceipt{}, authorityFailure(err)
	}

	if !receipt.matches(request) {
		return AuthorityReceipt{}, authorityFailure(errAuthorityConfiguration)
	}

	return receipt, nil
}

func validateAuthorityChange(
	ctx context.Context, service *AuthorityManagement, authorization Authorization, request identity.AuthorityChange,
) error {
	if service == nil || service.store == nil || authorization == nil {
		return errAuthorityConfiguration
	}

	err := localCommandContext(ctx)
	if err != nil {
		return err
	}

	_, err = request.Fingerprint()
	if err != nil {
		return ErrInvalidAuthorityChange
	}

	return nil
}

func authorityFailure(cause error) error {
	return localCommandFailure(cause, ErrAuthorityUnavailable, ErrForbidden, ErrUnauthenticated, ErrCommandConflict,
		ErrInvalidAuthorityChange, ErrAuthorityUserNotFound, ErrAuthorityInactive, ErrAuthorityUnchanged, ErrLastActiveOwner)
}
