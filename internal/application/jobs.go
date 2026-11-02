package application

import (
	"context"

	"github.com/RevoTale/cms-go/internal/core/jobs"
)

// JobClaimer commits one ready claim and its attempt before returning ownership to a worker.
type JobClaimer interface {
	Claim(ctx context.Context, kind jobs.Kind, duration jobs.LeaseDuration) (jobs.Lease, bool, error)
}

// JobHeartbeater renews only ownership that is current and unexpired after locking its job.
type JobHeartbeater interface {
	Heartbeat(ctx context.Context, lease jobs.Lease, duration jobs.LeaseDuration) (jobs.Lease, bool, error)
}

// JobCompleter commits storage success only for a current unexpired owner.
// The application must validate the actual effect/result before requesting completion.
type JobCompleter interface {
	Succeed(ctx context.Context, lease jobs.Lease) (bool, error)
}

// JobDispatcher commits the dispatch marker before the application may begin an external effect.
// False means permission was not granted; never perform the effect after false or an error.
type JobDispatcher interface {
	MarkDispatched(ctx context.Context, lease jobs.Lease) (bool, error)
}

// IdentityJobReader loads immutable typed input for the matching running claim.
// A successful read never grants authority to dispatch or complete an effect.
type IdentityJobReader interface {
	ReadIdentity(ctx context.Context, lease jobs.Lease) (jobs.IdentityCommand, bool, error)
}

// JobFailureWriter persists evidence-classified failure; callers must not guess provider outcomes.
type JobFailureWriter interface {
	Fail(ctx context.Context, lease jobs.Lease, class jobs.FailureClass) (bool, error)
}

// JobUnverifiedFailureWriter settles unknown results using actual current dispatch evidence.
// No marker means no authorized external effect; a marker requires an unknown terminal outcome.
type JobUnverifiedFailureWriter interface {
	FailUnverified(ctx context.Context, lease jobs.Lease) (bool, error)
}

// JobRetryScheduler commits a no-effect retry plan without retaining a running lease.
// Callers must first prove retry eligibility; false or error never authorizes another dispatch.
type JobRetryScheduler interface {
	ScheduleRetry(ctx context.Context, lease jobs.Lease, plan jobs.RetryPlan) (bool, error)
}

// JobExpiryReconciler closes one expired dispatched claim without retrying its uncertain effect.
// True means a matching job/head unknown result has committed; false grants no new authority.
type JobExpiryReconciler interface {
	QuarantineExpired(ctx context.Context, kind jobs.Kind) (bool, error)
}
