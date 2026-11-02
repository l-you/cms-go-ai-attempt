package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/jobs"
)

var errJobCompletion = errors.New("invalid job completion configuration or lease")

var _ application.JobCompleter = (*JobLeaseManager)(nil)

// Succeed atomically closes the job and retained attempt under fresh after-lock ownership.
func (manager *JobLeaseManager) Succeed(ctx context.Context, lease jobs.Lease) (bool, error) {
	snapshot := lease.Snapshot()

	_, err := jobs.NewLease(snapshot)
	if err != nil || manager.connection == nil ||
		manager.connection.PgConn() == nil || manager.connection.PgConn().TxStatus() != 'I' {
		return false, errJobCompletion
	}

	completed, err := sqlgen.New(manager.connection).CompleteJob(ctx, sqlgen.CompleteJobParams{
		JobID:   pgtype.UUID{Bytes: snapshot.JobID.Bytes(), Valid: true},
		OwnerID: pgtype.UUID{Bytes: snapshot.OwnerID.Bytes(), Valid: true},
		Kind:    int16(snapshot.Kind), AttemptNumber: snapshot.Attempt,
	})
	if err != nil {
		return false, fmt.Errorf("complete job: %w", connectionError{cause: err})
	}

	return completed, nil
}
