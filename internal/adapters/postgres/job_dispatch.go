package postgres

import (
	"context"
	"fmt"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/jobs"
)

var _ application.JobDispatcher = (*JobLeaseManager)(nil)

// MarkDispatched commits one dispatch permission under fresh after-lock ownership.
func (manager *JobLeaseManager) MarkDispatched(ctx context.Context, lease jobs.Lease) (bool, error) {
	parameters, err := manager.fenceParameters(lease)
	if err != nil {
		return false, err
	}

	granted, err := sqlgen.New(manager.connection).MarkJobDispatched(ctx, sqlgen.MarkJobDispatchedParams(parameters))
	if err != nil {
		return false, fmt.Errorf("mark job dispatched: %w", connectionError{cause: err})
	}

	return granted, nil
}
