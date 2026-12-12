package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/jobs"
)

var errPostRetentionStore = errors.New("invalid retention connection or lease")

// PostRetentionJobStore uses only the fixed-kind actions available to the private worker role.
type PostRetentionJobStore struct{ connection *pgx.Conn }

// NewPostRetentionJobStore binds a worker-owned idle connection.
func NewPostRetentionJobStore(connection *pgx.Conn) *PostRetentionJobStore {
	return &PostRetentionJobStore{connection: connection}
}

// Claim obtains the next ready or reclaimable retention job.
func (store *PostRetentionJobStore) Claim(
	ctx context.Context, kind jobs.Kind, duration jobs.LeaseDuration,
) (jobs.Lease, bool, error) {
	if kind != jobs.PrunePostAutosaves || !duration.Valid() || !store.available() {
		return jobs.Lease{}, false, errPostRetentionStore
	}

	row, err := sqlgen.New(store.connection).ClaimPostRetentionJob(ctx, duration.Milliseconds())

	return mapLocalWorkerLease(sqlgen.ClaimReadyJobRow(row), err, jobs.PrunePostAutosaves)
}

// Heartbeat renews the exact, still-open lease on the worker's second connection.
func (store *PostRetentionJobStore) Heartbeat(
	ctx context.Context, lease jobs.Lease, duration jobs.LeaseDuration,
) (jobs.Lease, bool, error) {
	if !store.available() || !duration.Valid() || lease.Snapshot().Kind != jobs.PrunePostAutosaves {
		return jobs.Lease{}, false, errPostRetentionStore
	}

	params, err := NewJobLeaseManager(store.connection).fenceParameters(lease)
	if err != nil {
		return jobs.Lease{}, false, err
	}

	row, err := sqlgen.New(store.connection).RenewPostRetentionJob(ctx, sqlgen.RenewPostRetentionJobParams{
		JobID: params.JobID, LeaseOwner: params.OwnerID, AttemptNumber: params.AttemptNumber,
		LeaseMilliseconds: duration.Milliseconds(),
	})

	return mapLocalWorkerLease(sqlgen.ClaimReadyJobRow(row), err, jobs.PrunePostAutosaves)
}

// PruneBatch returns the count only after its transaction commits.
func (store *PostRetentionJobStore) PruneBatch(ctx context.Context, lease jobs.Lease) (int32, error) {
	if !store.available() || lease.Snapshot().Kind != jobs.PrunePostAutosaves {
		return 0, errPostRetentionStore
	}

	params, err := NewJobLeaseManager(store.connection).fenceParameters(lease)
	if err != nil {
		return 0, err
	}

	count, err := sqlgen.New(store.connection).PruneClaimedPostAutosaves(ctx, sqlgen.PruneClaimedPostAutosavesParams{
		JobID: params.JobID, LeaseOwner: params.OwnerID, AttemptNumber: params.AttemptNumber,
	})
	if err != nil {
		return 0, fmt.Errorf("prune retention batch: %w", connectionError{cause: err})
	}

	if count == -1 {
		return 0, application.ErrJobOwnershipLost
	}

	return count, nil
}

func (store *PostRetentionJobStore) available() bool {
	return store != nil && store.connection != nil && store.connection.PgConn() != nil &&
		store.connection.PgConn().TxStatus() == 'I'
}

func mapLocalWorkerLease(row sqlgen.ClaimReadyJobRow, cause error, kind jobs.Kind) (jobs.Lease, bool, error) {
	if errors.Is(cause, pgx.ErrNoRows) {
		return jobs.Lease{}, false, nil
	}

	if cause != nil {
		return jobs.Lease{}, false, fmt.Errorf("operate local worker lease: %w", connectionError{cause: cause})
	}

	lease, err := mapJobClaim(row, kind)

	return lease, err == nil, err
}
