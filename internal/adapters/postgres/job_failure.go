package postgres

import (
	"context"
	"fmt"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/jobs"
)

var _ application.JobFailureWriter = (*JobLeaseManager)(nil)

// Fail commits an evidence-classified failure only under a fresh exact active lease.
func (manager *JobLeaseManager) Fail(ctx context.Context, lease jobs.Lease, class jobs.FailureClass) (bool, error) {
	_, supported := class.ActiveOutcome()
	if !supported {
		return false, errJobLeaseOperation
	}

	fence, err := manager.fenceParameters(lease)
	if err != nil {
		return false, err
	}

	granted, err := sqlgen.New(manager.connection).FailJob(ctx, sqlgen.FailJobParams{
		JobID: fence.JobID, OwnerID: fence.OwnerID, Kind: fence.Kind,
		AttemptNumber: fence.AttemptNumber, ErrorClass: int16(class),
	})
	if err != nil {
		return false, fmt.Errorf("fail job: %w", connectionError{cause: err})
	}

	return granted, nil
}
