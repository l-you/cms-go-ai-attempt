package application

import (
	"errors"
	"fmt"

	"github.com/RevoTale/cms-go/internal/core/jobs"
)

// ErrIdentityRetryIneligible denies retry without explicit supported no-effect evidence.
var ErrIdentityRetryIneligible = errors.New("identity retry is not eligible")

// PlanIdentityRetry authorizes only explicit retryable no-effect evidence for identity work.
// A copied lease is not current authority; scheduling must independently fence database ownership.
func PlanIdentityRetry(lease jobs.Lease, evidence IdentityFailureEvidence) (jobs.RetryPlan, error) {
	snapshot := lease.Snapshot()

	_, err := jobs.NewLease(snapshot)

	if err != nil || (snapshot.Kind != jobs.ProvisionIdentity && snapshot.Kind != jobs.DeactivateIdentity) ||
		!evidence.Valid() || evidence.Kind != IdentityRetryable || !evidence.RetryAllowed {
		return jobs.RetryPlan{}, ErrIdentityRetryIneligible
	}

	plan, err := jobs.NewRetryPlan(snapshot.Attempt, evidence.RetryAfter)
	if err != nil {
		return jobs.RetryPlan{}, fmt.Errorf("plan identity retry: %w", err)
	}

	return plan, nil
}
