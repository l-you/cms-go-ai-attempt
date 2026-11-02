package postgres

import (
	"context"
	"fmt"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/jobs"
)

var _ application.JobExpiryReconciler = (*JobLeaseManager)(nil)

// QuarantineExpired commits one expired marked head as unknown, never granting a provider replay.
func (manager *JobLeaseManager) QuarantineExpired(ctx context.Context, kind jobs.Kind) (bool, error) {
	if !kind.Valid() || manager.connection == nil || manager.connection.PgConn() == nil ||
		manager.connection.PgConn().TxStatus() != 'I' {
		return false, errJobLeaseOperation
	}

	applied, err := sqlgen.New(manager.connection).QuarantineExpiredJob(ctx, int16(kind))
	if err != nil {
		return false, fmt.Errorf("quarantine expired job: %w", connectionError{cause: err})
	}

	return applied, nil
}
