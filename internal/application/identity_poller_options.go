package application

import (
	"context"
	"errors"
	"time"

	"github.com/RevoTale/cms-go/internal/core/jobs"
)

const maximumIdentityPollStorage = 5 * time.Second
const maximumIdentityPollClaim = 2 * time.Minute

var errIdentityPollerConfiguration = errors.New("invalid identity poller configuration or claimed lease")

// JobClaimRunner supervises one claimed attempt and joins its work before return.
// Nil means verified durable claim settlement, not necessarily provider success.
type JobClaimRunner interface {
	Run(ctx context.Context, lease jobs.Lease) error
}

// JobPollPhase is the closed numeric phase classification for local failure reporting.
type JobPollPhase uint8

const (
	// PollQuarantine identifies expired marked-attempt reconciliation.
	PollQuarantine JobPollPhase = 1
	// PollClaim identifies committed claim acquisition and returned lease validation.
	PollClaim JobPollPhase = 2
	// PollExecution identifies supervised execution of one committed claim.
	PollExecution JobPollPhase = 3
)

// JobPollFailureReporter must record locally and return without blocking; no provider or DB I/O.
// Causes are redacted wrappers; arbitrary private diagnostics must never be unwrapped for logging.
type JobPollFailureReporter interface {
	ReportFailure(kind jobs.Kind, phase JobPollPhase, cause error)
}

// IdentityPollerOptions explicitly bound storage, claim lifetime and idle/error scheduling.
// Caller wires exclusive execution/claim/expiry storage and a separate heartbeat connection.
type IdentityPollerOptions struct {
	Claimer        JobClaimer
	Expiry         JobExpiryReconciler
	Runner         JobClaimRunner
	Reporter       JobPollFailureReporter
	Grant          jobs.LeaseDuration
	IdleWait       time.Duration
	ErrorWait      time.Duration
	StorageTimeout time.Duration
	ClaimTimeout   time.Duration
}

func (options IdentityPollerOptions) valid() bool {
	return options.Claimer != nil && options.Expiry != nil && options.Runner != nil && options.Reporter != nil &&
		options.Grant.Valid() && options.Grant.Milliseconds() >= leaseHeartbeatDivisor && options.validTimes()
}

func (options IdentityPollerOptions) validTimes() bool {
	return validPollDuration(options.IdleWait, time.Minute) &&
		validPollDuration(options.ErrorWait, time.Minute) && options.ErrorWait >= options.IdleWait &&
		validPollDuration(options.StorageTimeout, maximumIdentityPollStorage) &&
		validPollDuration(options.ClaimTimeout, maximumIdentityPollClaim)
}

func validPollDuration(value, maximum time.Duration) bool {
	return value >= time.Millisecond && value <= maximum && value%time.Millisecond == 0
}
