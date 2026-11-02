package postgres

import (
	"context"
	"fmt"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/jobs"
)

var _ application.JobUnverifiedFailureWriter = (*JobLeaseManager)(nil)

// FailUnverified derives known/unknown effect from the locked current attempt, never stale input.
func (manager *JobLeaseManager) FailUnverified(ctx context.Context, lease jobs.Lease) (bool, error) {
	fence, err := manager.fenceParameters(lease)
	if err != nil {
		return false, err
	}

	applied, err := sqlgen.New(manager.connection).SettleUnverifiedJob(ctx, sqlgen.SettleUnverifiedJobParams(fence))
	if err != nil {
		return false, fmt.Errorf("settle unverified job: %w", connectionError{cause: err})
	}

	return applied, nil
}
