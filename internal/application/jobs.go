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
