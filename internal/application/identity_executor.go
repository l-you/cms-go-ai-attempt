package application

import (
	"context"
	"errors"

	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/jobs"
)

var errIdentityExecutorConfiguration = errors.New("invalid identity executor configuration or command")

// IdentityExecutorOptions bind exclusive storage ports to private provider I/O.
type IdentityExecutorOptions struct {
	Reader     IdentityJobReader
	Dispatcher JobDispatcher
	Directory  IdentityDirectory
	Results    IdentityResultWriter
	Completer  JobCompleter
}

func (options IdentityExecutorOptions) valid() bool {
	return options.Reader != nil && options.Dispatcher != nil && options.Directory != nil &&
		options.Results != nil && options.Completer != nil
}

// IdentityExecutor executes a committed claim; caller owns lease maintenance and context bounds.
type IdentityExecutor struct{ options IdentityExecutorOptions }

// NewIdentityExecutor binds typed storage and provider ports without starting work.
func NewIdentityExecutor(options IdentityExecutorOptions) (*IdentityExecutor, error) {
	if !options.valid() {
		return nil, errIdentityExecutorConfiguration
	}

	return &IdentityExecutor{options: options}, nil
}

// Execute never retries provider effects or treats lost ownership as success.
func (executor *IdentityExecutor) Execute(ctx context.Context, lease jobs.Lease) error {
	if executor == nil || !executor.options.valid() {
		return errIdentityExecutorConfiguration
	}

	_, err := jobs.NewLease(lease.Snapshot())
	if err != nil {
		return errIdentityExecutorConfiguration
	}

	if ctx.Err() != nil {
		return identityExecutionFailure(ctx.Err())
	}

	command, found, err := executor.options.Reader.ReadIdentity(ctx, lease)
	if err != nil {
		return identityExecutionFailure(err)
	}

	if !found {
		return ErrJobOwnershipLost
	}

	if command.Kind() != lease.Snapshot().Kind {
		return errIdentityExecutorConfiguration
	}

	if command.Kind() == jobs.ProvisionIdentity {
		return executor.provision(ctx, lease, command)
	}

	if command.Kind() == jobs.DeactivateIdentity {
		return executor.deactivate(ctx, lease, command)
	}

	return errIdentityExecutorConfiguration
}

func (executor *IdentityExecutor) provision(ctx context.Context, lease jobs.Lease, command jobs.IdentityCommand) error {
	input, valid := command.Provision()
	if !valid {
		return errIdentityExecutorConfiguration
	}

	remoteID, found, err := executor.options.Directory.Find(ctx, input.CommandID, input.Email)
	if err != nil {
		return identityExecutionFailure(err)
	}

	if !found {
		remoteID, err = executor.create(ctx, lease, input)
		if err != nil {
			return identityExecutionFailure(err)
		}
	}

	if !remoteID.Valid() {
		return errIdentityExecutorConfiguration
	}

	applied, err := executor.options.Results.ApplyProvision(ctx, lease, input, remoteID)
	if err != nil {
		return identityExecutionFailure(err)
	}

	if !applied {
		return ErrJobOwnershipLost
	}

	return nil
}

func (executor *IdentityExecutor) create(
	ctx context.Context, lease jobs.Lease, input jobs.ProvisionIdentityInput,
) (identifier.ID, error) {
	granted, err := executor.options.Dispatcher.MarkDispatched(ctx, lease)
	if err != nil {
		return identifier.ID{}, identityExecutionFailure(err)
	}

	if !granted {
		return identifier.ID{}, ErrJobOwnershipLost
	}

	remoteID, err := executor.options.Directory.Create(ctx, input.CommandID, input.Email)
	if err == nil {
		return remoteID, nil
	}

	if !canResolveIdentityCreate(ctx, err) {
		return identifier.ID{}, identityExecutionFailure(err)
	}

	// Resolve only positive proof. Missing lookup never authorizes another Create.
	resolved, found, lookupErr := executor.options.Directory.Find(ctx, input.CommandID, input.Email)
	if lookupErr != nil {
		return identifier.ID{}, identityExecutionFailure(errors.Join(err, lookupErr))
	}

	if !found {
		return identifier.ID{}, identityExecutionFailure(err)
	}

	return resolved, nil
}

func canResolveIdentityCreate(ctx context.Context, cause error) bool {
	if ctx.Err() != nil {
		return false
	}

	if errors.Is(cause, ErrIdentityCommandConflict) {
		return true
	}

	var failure IdentityFailureError

	if !errors.As(cause, &failure) {
		return true
	}

	evidence, valid := failure.Evidence()

	return !valid || evidence.Kind == IdentityUncertain
}

func (executor *IdentityExecutor) deactivate(
	ctx context.Context, lease jobs.Lease, command jobs.IdentityCommand,
) error {
	target, valid := command.Deactivate()
	if !valid {
		return errIdentityExecutorConfiguration
	}

	granted, err := executor.options.Dispatcher.MarkDispatched(ctx, lease)
	if err != nil {
		return identityExecutionFailure(err)
	}

	if !granted {
		return ErrJobOwnershipLost
	}

	found, err := executor.options.Directory.Deactivate(ctx, target)
	if err != nil {
		return identityExecutionFailure(err)
	}

	if !found {
		return ErrIdentityTargetMissing
	}

	completed, err := executor.options.Completer.Succeed(ctx, lease)
	if err != nil {
		return identityExecutionFailure(err)
	}

	if !completed {
		return ErrJobOwnershipLost
	}

	return nil
}

var (
	// ErrJobOwnershipLost refuses mutation or completion without current ownership.
	ErrJobOwnershipLost = errors.New("job ownership lost")
	// ErrIdentityExecutionUnavailable hides provider traits and arbitrary port diagnostics.
	ErrIdentityExecutionUnavailable = errors.New("identity job execution unavailable")
	// ErrIdentityTargetMissing preserves explicit absence instead of fabricating success.
	ErrIdentityTargetMissing = errors.New("identity job target is absent")
)

type identityExecutionError struct{ cause error }

func identityExecutionFailure(cause error) error {
	return identityExecutionError{cause: cause}
}

func (identityExecutionError) Error() string         { return ErrIdentityExecutionUnavailable.Error() }
func (identityExecutionError) GoString() string      { return ErrIdentityExecutionUnavailable.Error() }
func (failure identityExecutionError) Unwrap() error { return failure.cause }
func (identityExecutionError) Is(target error) bool  { return target == ErrIdentityExecutionUnavailable }
