package application

import (
	"context"
	"errors"
	"sync/atomic"
	"time"

	"github.com/RevoTale/cms-go/internal/core/jobs"
)

var errLocalJobPolling = errors.New("invalid local job poller configuration")

// LocalJobPollerOptions binds one fixed local worker kind and its ports.
type LocalJobPollerOptions struct {
	Claimer        JobClaimer
	Kind           jobs.Kind
	Runner         JobClaimRunner
	Reporter       JobPollFailureReporter
	Grant          jobs.LeaseDuration
	IdleWait       time.Duration
	ErrorWait      time.Duration
	StorageTimeout time.Duration
	ClaimTimeout   time.Duration
}

// LocalJobPoller serves one local attempt at a time.
type LocalJobPoller struct {
	options LocalJobPollerOptions
	running atomic.Bool
}

// NewLocalJobPoller validates polling deadlines and storage ports.
func NewLocalJobPoller(options LocalJobPollerOptions) (*LocalJobPoller, error) {
	if options.Kind != jobs.PrunePostAutosaves && options.Kind != jobs.VerifyMediaUpload {
		return nil, errLocalJobPolling
	}

	if options.Claimer == nil || options.Runner == nil || options.Reporter == nil ||
		options.Grant.Milliseconds() < leaseHeartbeatDivisor {
		return nil, errLocalJobPolling
	}

	if !validLocalPollTimes(options) {
		return nil, errLocalJobPolling
	}

	var poller LocalJobPoller

	poller.options = options

	return &poller, nil
}

// Run joins active work before returning on cancellation.
func (poller *LocalJobPoller) Run(ctx context.Context) error {
	if poller == nil || poller.options.Claimer == nil || !poller.running.CompareAndSwap(false, true) {
		return errLocalJobPolling
	}
	defer poller.running.Store(false)

	for ctx.Err() == nil {
		worked, err := poller.claimAndRun(ctx)

		if ctx.Err() != nil {
			break
		}

		delay := poller.options.IdleWait
		if err != nil {
			delay = poller.options.ErrorWait
		} else if worked {
			continue
		}

		waitErr := waitIdentityPoll(ctx, delay)
		if waitErr != nil {
			return waitErr
		}
	}

	return jobRunFailure(errors.Join(ctx.Err(), context.Cause(ctx)))
}

func (poller *LocalJobPoller) claimAndRun(ctx context.Context) (bool, error) {
	storage, cancel := context.WithTimeout(ctx, poller.options.StorageTimeout)
	lease, found, err := poller.options.Claimer.Claim(storage, poller.options.Kind, poller.options.Grant)

	cancel()

	if err != nil {
		poller.report(ctx, PollClaim, err)

		return false, jobRunFailure(err)
	}

	if !found || ctx.Err() != nil {
		return false, jobRunFailure(ctx.Err())
	}

	execution, stop := context.WithTimeout(ctx, poller.options.ClaimTimeout)
	defer stop()

	err = poller.options.Runner.Run(execution, lease)
	poller.report(ctx, PollExecution, err)

	return err == nil, jobRunFailure(err)
}

func (poller *LocalJobPoller) report(ctx context.Context, phase JobPollPhase, err error) {
	if err != nil && ctx.Err() == nil {
		poller.options.Reporter.ReportFailure(poller.options.Kind, phase, jobRunFailure(err))
	}
}

func validLocalPollTimes(options LocalJobPollerOptions) bool {
	return validPollDuration(options.IdleWait, time.Minute) && validPollDuration(options.ErrorWait, time.Minute) &&
		options.ErrorWait >= options.IdleWait && validPollDuration(options.StorageTimeout, maximumIdentityPollStorage) &&
		validPollDuration(options.ClaimTimeout, maximumIdentityPollClaim)
}
