package postgres

import (
	"context"
	"fmt"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/jobs"
)

var _ application.JobRetryScheduler = (*JobLeaseManager)(nil)

// ScheduleRetry commits a retained failed head and queued delay under exact fresh ownership.
// The application must independently establish no-effect eligibility before calling this port.
func (manager *JobLeaseManager) ScheduleRetry(
	ctx context.Context, lease jobs.Lease, plan jobs.RetryPlan,
) (bool, error) {
	snapshot := plan.Snapshot()
	if !plan.Valid() || snapshot.Attempt != lease.Snapshot().Attempt {
		return false, errJobLeaseOperation
	}

	fence, err := manager.fenceParameters(lease)
	if err != nil {
		return false, err
	}

	granted, err := sqlgen.New(manager.connection).ScheduleJobRetry(ctx, sqlgen.ScheduleJobRetryParams{
		JobID: fence.JobID, OwnerID: fence.OwnerID, Kind: fence.Kind, AttemptNumber: fence.AttemptNumber,
		DelayMs: snapshot.DelayMS, MinimumMs: snapshot.ProviderMinimumMS,
	})
	if err != nil {
		return false, fmt.Errorf("schedule job retry: %w", connectionError{cause: err})
	}

	return granted, nil
}
