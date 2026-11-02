package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/jobs"
)

var errJobClaim = errors.New("invalid job claim configuration or row")

var _ application.JobClaimer = (*JobClaimer)(nil)

// JobClaimer uses an exclusively owned idle connection; caller owns acquisition and release.
type JobClaimer struct{ connection *pgx.Conn }

// NewJobClaimer accepts a direct or pool-acquired connection, never a caller transaction.
func NewJobClaimer(connection *pgx.Conn) *JobClaimer {
	return &JobClaimer{connection: connection}
}

// Claim returns only after the atomic statement and deferred constraints have committed.
func (claimer *JobClaimer) Claim(
	ctx context.Context, kind jobs.Kind, duration jobs.LeaseDuration,
) (jobs.Lease, bool, error) {
	if !kind.Valid() || !duration.Valid() || claimer.connection == nil ||
		claimer.connection.PgConn() == nil || claimer.connection.PgConn().TxStatus() != 'I' {
		return jobs.Lease{}, false, errJobClaim
	}

	row, err := sqlgen.New(claimer.connection).ClaimQueuedJob(ctx, sqlgen.ClaimQueuedJobParams{
		Kind: int16(kind), LeaseMilliseconds: duration.Milliseconds(),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return jobs.Lease{}, false, nil
	}

	if err != nil {
		return jobs.Lease{}, false, fmt.Errorf("claim job: %w", connectionError{cause: err})
	}

	lease, err := mapJobClaim(row, kind)
	if err != nil {
		return jobs.Lease{}, false, err
	}

	return lease, true, nil
}

func mapJobClaim(row sqlgen.ClaimQueuedJobRow, expected jobs.Kind) (jobs.Lease, error) {
	if !row.ID.Valid || !row.LeaseOwner.Valid || jobs.Kind(row.JobKind) != expected ||
		!validJobClaimTimes(row) {
		return jobs.Lease{}, errJobClaim
	}

	jobID, err := identifier.FromBytes(row.ID.Bytes)
	if err != nil {
		return jobs.Lease{}, errJobClaim
	}

	ownerID, err := identifier.FromBytes(row.LeaseOwner.Bytes)
	if err != nil {
		return jobs.Lease{}, errJobClaim
	}

	lease, err := jobs.NewLease(jobs.LeaseSnapshot{
		JobID: jobID, OwnerID: ownerID, Kind: expected, Attempt: row.AttemptCount,
		GrantedAt: row.UpdatedAt.Time, ExpiresAt: row.LeaseExpiresAt.Time,
	})
	if err != nil {
		return jobs.Lease{}, errJobClaim
	}

	return lease, nil
}

func validJobClaimTimes(row sqlgen.ClaimQueuedJobRow) bool {
	return row.UpdatedAt.Valid && row.UpdatedAt.InfinityModifier == pgtype.Finite &&
		row.LeaseExpiresAt.Valid && row.LeaseExpiresAt.InfinityModifier == pgtype.Finite
}
