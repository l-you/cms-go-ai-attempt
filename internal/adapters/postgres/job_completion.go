package postgres

import (
	"context"
	"fmt"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/jobs"
)

var _ application.JobCompleter = (*JobLeaseManager)(nil)

// Succeed atomically closes the job and retained attempt under fresh after-lock ownership.
func (manager *JobLeaseManager) Succeed(ctx context.Context, lease jobs.Lease) (bool, error) {
	parameters, err := manager.fenceParameters(lease)
	if err != nil {
		return false, err
	}

	granted, err := sqlgen.New(manager.connection).CompleteJob(ctx, parameters)
	if err != nil {
		return false, fmt.Errorf("complete job: %w", connectionError{cause: err})
	}

	return granted, nil
}
