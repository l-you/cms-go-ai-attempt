package application

import (
	"context"
	"errors"
	"fmt"

	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/identity"
)

// ProvisionTransaction owns one local transaction; LockActor holds authority until commit/rollback.
type ProvisionTransaction interface {
	LockActor(ctx context.Context, actor identifier.ID) (identity.User, bool, error)
	// AcceptProvision atomically compares scoped idempotency and records job/receipt/audit.
	// It performs no provider work and cannot commit independently of the transaction callback.
	AcceptProvision(
		ctx context.Context, actor identifier.ID, audit AuditContext, request identity.ProvisionRequest,
	) (identifier.ID, error)
}

// ProvisionStore owns begin/commit/rollback. Callback errors roll back; commit errors may be
// indeterminate and must not report success. Retry uses the same scoped command key.
type ProvisionStore interface {
	TransactProvision(ctx context.Context, work func(ProvisionTransaction) error) error
}

var (
	// ErrInvalidProvisionRequest denotes an unconstructed/invalid command body.
	ErrInvalidProvisionRequest = errors.New("invalid provision request")
	// ErrCommandConflict preserves a scoped idempotency key already accepted with different input.
	ErrCommandConflict = errors.New("command conflicts with accepted request")
	// ErrProvisionUnavailable redacts unexpected acceptance infrastructure failures.
	ErrProvisionUnavailable   = errors.New("provisioning unavailable")
	errProvisionConfiguration = errors.New("invalid provisioning configuration or receipt")
	errOwnerCommandContext    = errors.New("owner command requires a bounded context")
	errOwnerPrincipal         = errors.New("invalid owner principal")
)

// Provisioning owns authorization and transaction-local authority policy without private provider access.
type Provisioning struct{ store ProvisionStore }

// NewProvisioning requires a transaction-owning local storage port.
func NewProvisioning(store ProvisionStore) (*Provisioning, error) {
	if store == nil {
		return nil, errProvisionConfiguration
	}

	return &Provisioning{store: store}, nil
}

// Provision accepts only current active OWNER intent and returns a receipt only after storage commit.
func (service *Provisioning) Provision(
	ctx context.Context, authorization Authorization, request identity.ProvisionRequest,
) (identifier.ID, error) {
	err := validateProvision(ctx, service, authorization, request)
	if err != nil {
		return identifier.ID{}, provisionFailure(err)
	}

	principal, err := authorization.Require(ctx, identity.ManageUsers)
	if err != nil {
		return identifier.ID{}, provisionFailure(err)
	}

	err = validateOwnerPrincipal(principal)
	if err != nil {
		return identifier.ID{}, provisionFailure(err)
	}

	var receipt identifier.ID

	err = service.store.TransactProvision(ctx, func(transaction ProvisionTransaction) error {
		var acceptError error

		receipt, acceptError = acceptProvision(ctx, transaction, principal, request)

		return acceptError
	})
	if err != nil {
		return identifier.ID{}, provisionFailure(err)
	}

	if !receipt.IsV7() {
		return identifier.ID{}, provisionFailure(errProvisionConfiguration)
	}

	return receipt, nil
}

func acceptProvision(
	ctx context.Context, transaction ProvisionTransaction, principal Principal, request identity.ProvisionRequest,
) (identifier.ID, error) {
	if transaction == nil {
		return identifier.ID{}, errProvisionConfiguration
	}

	err := ownerCommandContext(ctx)
	if err != nil {
		return identifier.ID{}, provisionFailure(err)
	}

	actor, found, err := transaction.LockActor(ctx, principal.ID())
	if err != nil {
		return identifier.ID{}, provisionFailure(err)
	}

	err = ownerCommandContext(ctx)
	if err != nil {
		return identifier.ID{}, provisionFailure(err)
	}

	if !currentOwner(actor, found, principal.ID()) {
		return identifier.ID{}, ErrForbidden
	}

	receipt, err := transaction.AcceptProvision(ctx, actor.ID(),
		AuditContext{RequestID: principal.RequestID()}, request)
	if err != nil {
		return identifier.ID{}, provisionFailure(err)
	}

	err = ownerCommandContext(ctx)
	if err != nil {
		return identifier.ID{}, provisionFailure(err)
	}

	if !receipt.IsV7() {
		return identifier.ID{}, errProvisionConfiguration
	}

	return receipt, nil
}

type ownerCommandError struct {
	kind  error
	cause error
}

func (failure ownerCommandError) Error() string        { return failure.kind.Error() }
func (failure ownerCommandError) GoString() string     { return failure.kind.Error() }
func (failure ownerCommandError) Unwrap() error        { return failure.cause }
func (failure ownerCommandError) Is(target error) bool { return target == failure.kind }

func provisionFailure(cause error) error {
	return ownerCommandFailure(cause, ErrProvisionUnavailable, ErrForbidden, ErrUnauthenticated, ErrCommandConflict,
		ErrInvalidProvisionRequest)
}

func ownerCommandFailure(cause, unavailable error, expected ...error) error {
	for _, kind := range expected {
		if errors.Is(cause, kind) {
			return ownerCommandError{kind: kind, cause: cause}
		}
	}

	return ownerCommandError{kind: unavailable, cause: cause}
}

func validateProvision(
	ctx context.Context, service *Provisioning, authorization Authorization, request identity.ProvisionRequest,
) error {
	if service == nil || service.store == nil || authorization == nil {
		return errProvisionConfiguration
	}

	err := ownerCommandContext(ctx)
	if err != nil {
		return err
	}

	_, err = request.Fingerprint()
	if err != nil {
		return ErrInvalidProvisionRequest
	}

	return nil
}

func ownerCommandContext(ctx context.Context) error {
	if ctx == nil {
		return errOwnerCommandContext
	}

	if _, bounded := ctx.Deadline(); !bounded {
		return errOwnerCommandContext
	}

	cause := ctx.Err()
	if cause != nil {
		return fmt.Errorf("owner command context: %w", cause)
	}

	return nil
}

func validateOwnerPrincipal(principal Principal) error {
	if !principal.Role().Allows(identity.ManageUsers) {
		return ErrForbidden
	}

	if !principal.ID().IsV7() || principal.RequestID() == "" ||
		len(principal.RequestID()) > maximumAuditRequestIDBytes {
		return errOwnerPrincipal
	}

	return nil
}

func currentOwner(actor identity.User, found bool, expected identifier.ID) bool {
	return found && actor.ID() == expected && actor.Active() && actor.Role().Allows(identity.ManageUsers)
}
