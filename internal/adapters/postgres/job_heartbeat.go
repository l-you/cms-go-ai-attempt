package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/jobs"
)

var errJobHeartbeat = errors.New("invalid job heartbeat configuration or lease")

var _ application.JobHeartbeater = (*JobLeaseManager)(nil)

// JobLeaseManager uses an exclusively owned idle connection; caller owns acquisition/release.
type JobLeaseManager struct{ connection *pgx.Conn }

// NewJobLeaseManager accepts a direct or pool-acquired connection, never a caller transaction.
func NewJobLeaseManager(connection *pgx.Conn) *JobLeaseManager {
	return &JobLeaseManager{connection: connection}
}

// Heartbeat commits matching job/attempt expiry before returning a fresh fencing snapshot.
func (manager *JobLeaseManager) Heartbeat(
	ctx context.Context, lease jobs.Lease, duration jobs.LeaseDuration,
) (jobs.Lease, bool, error) {
	snapshot := lease.Snapshot()

	_, err := jobs.NewLease(snapshot)
	if err != nil || !duration.Valid() || manager.connection == nil ||
		manager.connection.PgConn() == nil || manager.connection.PgConn().TxStatus() != 'I' {
		return jobs.Lease{}, false, errJobHeartbeat
	}

	row, err := sqlgen.New(manager.connection).HeartbeatJob(ctx, sqlgen.HeartbeatJobParams{
		JobID:   pgtype.UUID{Bytes: snapshot.JobID.Bytes(), Valid: true},
		OwnerID: pgtype.UUID{Bytes: snapshot.OwnerID.Bytes(), Valid: true},
		Kind:    int16(snapshot.Kind), AttemptNumber: snapshot.Attempt, LeaseMilliseconds: duration.Milliseconds(),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return jobs.Lease{}, false, nil
	}

	if err != nil {
		return jobs.Lease{}, false, fmt.Errorf("heartbeat job: %w", connectionError{cause: err})
	}

	renewed, err := mapJobClaim(sqlgen.ClaimReadyJobRow(row), snapshot.Kind)
	if err != nil {
		return jobs.Lease{}, false, err
	}

	return renewed, true, nil
}
