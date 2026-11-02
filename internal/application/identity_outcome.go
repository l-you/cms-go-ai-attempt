package application

import (
	"context"
	"errors"

	"github.com/RevoTale/cms-go/internal/core/jobs"
)

var errIdentityOutcomeConfiguration = errors.New("invalid identity outcome configuration or lease")

// IdentityOutcomeExecutorOptions bind claimed identity execution to durable outcome ports.
type IdentityOutcomeExecutorOptions struct {
	Executor   JobExecutor
	Failures   JobFailureWriter
	Unverified JobUnverifiedFailureWriter
	Retries    JobRetryScheduler
}

func (options IdentityOutcomeExecutorOptions) valid() bool {
	return options.Executor != nil && options.Failures != nil && options.Unverified != nil && options.Retries != nil
}

// IdentityOutcomeExecutor settles one claimed identity attempt, never loops or repeats provider effects.
// Execute returns nil only after a verified durable claim settlement, including a queued retry.
type IdentityOutcomeExecutor struct {
	options IdentityOutcomeExecutorOptions
}

// NewIdentityOutcomeExecutor wires application outcome policy without starting work.
func NewIdentityOutcomeExecutor(options IdentityOutcomeExecutorOptions) (*IdentityOutcomeExecutor, error) {
	if !options.valid() {
		return nil, errIdentityOutcomeConfiguration
	}

	return &IdentityOutcomeExecutor{options: options}, nil
}

// Execute requires caller-owned bounded supervision and exclusive storage ports honoring cancellation.
func (executor *IdentityOutcomeExecutor) Execute(ctx context.Context, lease jobs.Lease) error {
	if executor == nil || !executor.options.valid() {
		return errIdentityOutcomeConfiguration
	}

	if !validIdentityOutcomeLease(lease) {
		return errIdentityOutcomeConfiguration
	}

	if ctx.Err() != nil {
		return identityExecutionFailure(errors.Join(ctx.Err(), context.Cause(ctx)))
	}

	cause := executor.options.Executor.Execute(ctx, lease)
	if cause == nil {
		return nil
	}

	if errors.Is(cause, ErrJobOwnershipLost) || ctx.Err() != nil {
		return identityExecutionFailure(errors.Join(cause, ctx.Err(), context.Cause(ctx)))
	}

	applied, err := executor.settle(ctx, lease, cause)
	if err != nil {
		return identityExecutionFailure(errors.Join(cause, err))
	}

	if !applied {
		return identityExecutionFailure(errors.Join(cause, ErrJobOwnershipLost))
	}

	return nil
}

func (executor *IdentityOutcomeExecutor) settle(ctx context.Context, lease jobs.Lease, cause error) (bool, error) {
	evidence, verified := decisiveIdentityFailure(cause)

	var (
		applied bool
		err     error
	)

	switch {
	case !verified || evidence.Kind == IdentityUncertain:
		applied, err = executor.options.Unverified.FailUnverified(ctx, lease)
	case evidence.Kind == IdentityRetryable:
		plan, planErr := PlanIdentityRetry(lease, evidence)
		if planErr == nil {
			applied, err = executor.options.Retries.ScheduleRetry(ctx, lease, plan)
		} else {
			// Refusing automatic retry does not erase the verified no-effect response.
			applied, err = executor.options.Failures.Fail(ctx, lease, jobs.KnownFailure)
		}
	default:
		applied, err = executor.options.Failures.Fail(ctx, lease, jobs.KnownFailure)
	}

	if err != nil {
		return false, identityExecutionFailure(err)
	}

	return applied, nil
}

// The first explicit response on a single operation chain owns classification. Unary joins
// are transparent; multiple operation causes cannot establish which effect a retry refers to.
func decisiveIdentityFailure(cause error) (IdentityFailureEvidence, bool) {
	var absent IdentityFailureEvidence

	for current := cause; current != nil; {
		if joined, ok := current.(interface{ Unwrap() []error }); ok {
			causes := joined.Unwrap()
			if len(causes) != 1 {
				return absent, false
			}

			current = causes[0]

			continue
		}

		if carrier, ok := current.(interface {
			identityFailureEvidence() (IdentityFailureEvidence, bool)
		}); ok {
			evidence, valid := carrier.identityFailureEvidence()

			return evidence, valid && evidence.Valid()
		}

		current = errors.Unwrap(current)
	}

	if errors.Is(cause, ErrIdentityTargetMissing) || errors.Is(cause, ErrIdentityMappingConflict) {
		return IdentityFailureEvidence{Kind: IdentityRejected, RetryAfter: 0, RetryAllowed: false}, true
	}

	return absent, false
}

func validIdentityOutcomeLease(lease jobs.Lease) bool {
	snapshot := lease.Snapshot()
	_, err := jobs.NewLease(snapshot)

	return err == nil && (snapshot.Kind == jobs.ProvisionIdentity || snapshot.Kind == jobs.DeactivateIdentity)
}
