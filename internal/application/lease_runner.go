package application

import (
	"context"
	"errors"
	"sync/atomic"
	"time"

	"github.com/RevoTale/cms-go/internal/core/jobs"
)

const leaseHeartbeatDivisor = 3

var (
	errLeaseRunnerConfiguration = errors.New("invalid lease runner configuration or context")
	// ErrJobRunUnavailable hides arbitrary executor/storage diagnostics while retaining causes.
	ErrJobRunUnavailable = errors.New("job execution unavailable")
)

// JobExecutor returns nil only after verified durable claim settlement; it must honor cancellation.
// Settlement may be terminal success/failure/unknown or a retained queued retry, never an invented effect.
type JobExecutor interface {
	Execute(ctx context.Context, lease jobs.Lease) error
}

// LeaseRunner supervises one claim; heartbeat and executor must own separate storage connections.
type LeaseRunner struct {
	executor    JobExecutor
	heartbeater JobHeartbeater
	grant       jobs.LeaseDuration
	interval    time.Duration
	executing   atomic.Bool
}

// NewLeaseRunner uses one third of a grant for scheduling and maximum heartbeat duration.
func NewLeaseRunner(executor JobExecutor, heartbeater JobHeartbeater, grant jobs.LeaseDuration) (*LeaseRunner, error) {
	if executor == nil || heartbeater == nil || !grant.Valid() || grant.Milliseconds() < leaseHeartbeatDivisor {
		return nil, errLeaseRunnerConfiguration
	}

	var runner LeaseRunner

	runner.executor, runner.heartbeater, runner.grant = executor, heartbeater, grant
	runner.interval = time.Duration(grant.Milliseconds()/leaseHeartbeatDivisor) * time.Millisecond

	return &runner, nil
}

// Run requires a deadline, verifies ownership before execution and joins work before returning.
func (runner *LeaseRunner) Run(ctx context.Context, lease jobs.Lease) error {
	if runner == nil || runner.executor == nil || runner.heartbeater == nil || runner.interval <= 0 {
		return errLeaseRunnerConfiguration
	}

	if !runner.executing.CompareAndSwap(false, true) {
		return errLeaseRunnerConfiguration
	}
	defer runner.executing.Store(false)

	if ctx.Err() != nil {
		return jobRunFailure(errors.Join(ctx.Err(), context.Cause(ctx)))
	}

	if _, bounded := ctx.Deadline(); !bounded {
		return errLeaseRunnerConfiguration
	}

	_, err := jobs.NewLease(lease.Snapshot())
	if err != nil {
		return errLeaseRunnerConfiguration
	}

	renewed, err := runner.renew(ctx, lease)
	if err != nil {
		return jobRunFailure(errors.Join(err, ctx.Err(), context.Cause(ctx)))
	}

	return runner.supervise(ctx, renewed)
}

func (runner *LeaseRunner) renew(ctx context.Context, lease jobs.Lease) (jobs.Lease, error) {
	deadline := time.Now().Add(runner.interval)
	if lease.Snapshot().ExpiresAt.Before(deadline) {
		deadline = lease.Snapshot().ExpiresAt
	}

	if !deadline.After(time.Now()) {
		return jobs.Lease{}, ErrJobOwnershipLost
	}

	operation, cancel := context.WithDeadline(ctx, deadline)
	defer cancel()

	renewed, found, err := runner.heartbeater.Heartbeat(operation, lease, runner.grant)
	if err != nil {
		return jobs.Lease{}, jobRunFailure(err)
	}

	if !found {
		return jobs.Lease{}, ErrJobOwnershipLost
	}

	if !validLeaseRenewal(lease, renewed) {
		return jobs.Lease{}, ErrJobOwnershipLost
	}

	return renewed, nil
}

func (runner *LeaseRunner) supervise(ctx context.Context, lease jobs.Lease) error {
	operation, cancelCause := context.WithCancelCause(ctx)

	cancel := func() { cancelCause(nil) }
	defer cancel()

	completed := make(chan error, 1)

	go func(claim jobs.Lease) {
		result := runner.executor.Execute(operation, claim)

		cancel()

		completed <- result
	}(lease)

	expiry := time.AfterFunc(time.Until(lease.Snapshot().ExpiresAt), func() { cancelCause(ErrJobOwnershipLost) })
	defer expiry.Stop()

	heartbeat := time.NewTicker(runner.interval)
	defer heartbeat.Stop()

	for {
		select {
		case result := <-completed:
			return leaseExecutionResult(result, leaseRunStopCause(ctx, operation))
		case <-operation.Done():
			return joinLeaseExecution(cancel, completed, leaseRunStopCause(ctx, operation))
		case <-heartbeat.C:
			renewed, err := runner.renew(operation, lease)
			if err != nil {
				if operation.Err() != nil {
					reason := leaseRunStopCause(ctx, operation)
					if reason == nil {
						err = nil
					} else {
						err = errors.Join(err, reason)
					}
				}

				return joinLeaseExecution(cancel, completed, err)
			}

			lease = renewed
			expiry.Reset(time.Until(lease.Snapshot().ExpiresAt))
		}
	}
}

func leaseRunStopCause(parent, operation context.Context) error {
	if parent.Err() != nil {
		return errors.Join(parent.Err(), context.Cause(parent), context.Cause(operation))
	}

	if errors.Is(context.Cause(operation), ErrJobOwnershipLost) {
		return ErrJobOwnershipLost
	}

	return nil
}

func validLeaseRenewal(previous, renewed jobs.Lease) bool {
	before, after := previous.Snapshot(), renewed.Snapshot()

	_, err := jobs.NewLease(after)
	if err != nil {
		return false
	}

	return after.JobID == before.JobID && after.OwnerID == before.OwnerID && after.Kind == before.Kind &&
		after.Attempt == before.Attempt && !after.ExpiresAt.Before(before.ExpiresAt) && after.ExpiresAt.After(time.Now())
}

func joinLeaseExecution(cancel context.CancelFunc, completed <-chan error, reason error) error {
	cancel()

	return leaseExecutionResult(<-completed, reason)
}

func leaseExecutionResult(result, reason error) error {
	if result == nil {
		// A verified durable claim settlement may win concurrent heartbeat refusal or cancellation.
		return nil
	}

	return jobRunFailure(errors.Join(reason, result))
}

type jobRunError struct{ cause error }

func jobRunFailure(cause error) error {
	if cause == nil {
		return nil
	}

	return jobRunError{cause: cause}
}

func (jobRunError) Error() string         { return ErrJobRunUnavailable.Error() }
func (jobRunError) GoString() string      { return ErrJobRunUnavailable.Error() }
func (failure jobRunError) Unwrap() error { return failure.cause }
func (jobRunError) Is(target error) bool  { return target == ErrJobRunUnavailable }
