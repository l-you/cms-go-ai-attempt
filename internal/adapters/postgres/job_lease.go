package postgres

import (
	"errors"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/core/jobs"
)

var errJobLeaseOperation = errors.New("invalid job lease operation configuration or lease")

func (manager *JobLeaseManager) fenceParameters(lease jobs.Lease) (sqlgen.CompleteJobParams, error) {
	snapshot := lease.Snapshot()

	_, err := jobs.NewLease(snapshot)
	if err != nil || manager.connection == nil ||
		manager.connection.PgConn() == nil || manager.connection.PgConn().TxStatus() != 'I' {
		return sqlgen.CompleteJobParams{}, errJobLeaseOperation
	}

	return sqlgen.CompleteJobParams{
		JobID:   pgtype.UUID{Bytes: snapshot.JobID.Bytes(), Valid: true},
		OwnerID: pgtype.UUID{Bytes: snapshot.OwnerID.Bytes(), Valid: true},
		Kind:    int16(snapshot.Kind), AttemptNumber: snapshot.Attempt,
	}, nil
}
