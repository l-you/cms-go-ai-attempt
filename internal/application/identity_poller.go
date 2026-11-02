package application

import (
	"context"
	"errors"
	"sync/atomic"
	"time"

	"github.com/RevoTale/cms-go/internal/core/jobs"
)

// IdentityPoller alternates identity kinds with one active supervised claim and bounded I/O.
type IdentityPoller struct {
	options IdentityPollerOptions
	running atomic.Bool
}

// NewIdentityPoller binds application ports; it starts no goroutines or provider work.
func NewIdentityPoller(options IdentityPollerOptions) (*IdentityPoller, error) {
	if !options.valid() {
		return nil, errIdentityPollerConfiguration
	}

	var poller IdentityPoller

	poller.options = options

	return &poller, nil
}

// Run polls until cancellation, joins every claim, and rejects overlapping use of its ports.
func (poller *IdentityPoller) Run(ctx context.Context) error {
	if poller == nil || !poller.options.valid() {
		return errIdentityPollerConfiguration
	}

	if !poller.running.CompareAndSwap(false, true) {
		return errIdentityPollerConfiguration
	}
	defer poller.running.Store(false)

	return poller.pollLoop(ctx)
}

func (poller *IdentityPoller) pollLoop(ctx context.Context) error {
	kind := jobs.ProvisionIdentity

	for {
		if ctx.Err() != nil {
			return jobRunFailure(errors.Join(ctx.Err(), context.Cause(ctx)))
		}

		worked, err := poller.pollKind(ctx, kind)
		kind = nextIdentityKind(kind)

		if ctx.Err() != nil {
			return jobRunFailure(errors.Join(err, ctx.Err(), context.Cause(ctx)))
		}

		delay := poller.options.IdleWait
		if err != nil {
			delay = poller.options.ErrorWait
		} else if worked {
			delay = 0
		}

		if delay > 0 {
			waitErr := waitIdentityPoll(ctx, delay)
			if waitErr != nil {
				return jobRunFailure(errors.Join(err, waitErr, context.Cause(ctx)))
			}
		}
	}
}

func (poller *IdentityPoller) pollKind(ctx context.Context, kind jobs.Kind) (bool, error) {
	operation, cancel := context.WithTimeout(ctx, poller.options.StorageTimeout)
	quarantined, err := poller.options.Expiry.QuarantineExpired(operation, kind)

	cancel()

	if err != nil {
		return false, poller.failure(ctx, kind, PollQuarantine, err)
	}

	if ctx.Err() != nil {
		return quarantined, jobRunFailure(ctx.Err())
	}

	worked, err := poller.claimAndRun(ctx, kind)

	return quarantined || worked, err
}

func (poller *IdentityPoller) claimAndRun(ctx context.Context, kind jobs.Kind) (bool, error) {
	operation, cancel := context.WithTimeout(ctx, poller.options.StorageTimeout)
	lease, found, err := poller.options.Claimer.Claim(operation, kind, poller.options.Grant)

	cancel()

	if err != nil {
		return false, poller.failure(ctx, kind, PollClaim, err)
	}

	if !found || ctx.Err() != nil {
		return false, jobRunFailure(ctx.Err())
	}

	_, err = jobs.NewLease(lease.Snapshot())
	if err != nil || lease.Snapshot().Kind != kind {
		return false, poller.failure(ctx, kind, PollClaim, errIdentityPollerConfiguration)
	}

	execution, stop := context.WithTimeout(ctx, poller.options.ClaimTimeout)
	err = poller.options.Runner.Run(execution, lease)

	stop()

	if err != nil {
		return false, poller.failure(ctx, kind, PollExecution, err)
	}

	return true, nil
}

func (poller *IdentityPoller) failure(
	ctx context.Context, kind jobs.Kind, phase JobPollPhase, cause error,
) error {
	safe := jobRunFailure(cause)
	if ctx.Err() == nil {
		poller.options.Reporter.ReportFailure(kind, phase, safe)
	}

	return safe
}

func nextIdentityKind(kind jobs.Kind) jobs.Kind {
	if kind == jobs.ProvisionIdentity {
		return jobs.DeactivateIdentity
	}

	return jobs.ProvisionIdentity
}

func waitIdentityPoll(ctx context.Context, delay time.Duration) error {
	timer := time.NewTimer(delay)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return jobRunFailure(ctx.Err())
	case <-timer.C:
		return nil
	}
}
