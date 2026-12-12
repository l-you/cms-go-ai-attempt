package postgres

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/jobs"
)

// MediaJobStore uses the fixed media grants on an owned idle connection.
type MediaJobStore struct{ manager *JobLeaseManager }

// NewMediaJobStore binds one worker-owned connection.
func NewMediaJobStore(connection *pgx.Conn) *MediaJobStore {
	return &MediaJobStore{manager: NewJobLeaseManager(connection)}
}

// Claim obtains a committed verification attempt, including eligible expired work.
func (store *MediaJobStore) Claim(
	ctx context.Context, kind jobs.Kind, duration jobs.LeaseDuration,
) (jobs.Lease, bool, error) {
	if store == nil || store.manager == nil || kind != jobs.VerifyMediaUpload || !duration.Valid() {
		return jobs.Lease{}, false, errJobLeaseOperation
	}

	connection := store.manager.connection
	if connection == nil || connection.PgConn() == nil || connection.PgConn().TxStatus() != 'I' {
		return jobs.Lease{}, false, errJobLeaseOperation
	}

	row, err := sqlgen.New(connection).ClaimMediaVerificationJob(ctx, duration.Milliseconds())

	return mapLocalWorkerLease(sqlgen.ClaimReadyJobRow(row), err, kind)
}

// Heartbeat renews the exact current attempt without shortening its grant.
func (store *MediaJobStore) Heartbeat(
	ctx context.Context, lease jobs.Lease, duration jobs.LeaseDuration,
) (jobs.Lease, bool, error) {
	if !duration.Valid() {
		return jobs.Lease{}, false, errJobLeaseOperation
	}

	params, err := store.fence(lease)
	if err != nil {
		return jobs.Lease{}, false, err
	}

	row, err := sqlgen.New(store.manager.connection).RenewMediaVerificationJob(ctx, sqlgen.RenewMediaVerificationJobParams{
		JobID: params.JobID, LeaseOwner: params.OwnerID, AttemptNumber: params.AttemptNumber,
		LeaseMilliseconds: duration.Milliseconds(),
	})

	return mapLocalWorkerLease(sqlgen.ClaimReadyJobRow(row), err, jobs.VerifyMediaUpload)
}

// ReadWork returns the accepted storage observation while the attempt still owns the job.
func (store *MediaJobStore) ReadWork(
	ctx context.Context, lease jobs.Lease,
) (identifier.ID, application.MediaUploadObservation, error) {
	params, err := store.fence(lease)
	if err != nil {
		return identifier.ID{}, application.MediaUploadObservation{}, err
	}

	row, err := sqlgen.New(store.manager.connection).ReadMediaVerificationWork(ctx, sqlgen.ReadMediaVerificationWorkParams{
		JobID: params.JobID, LeaseOwner: params.OwnerID, AttemptNumber: params.AttemptNumber,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return identifier.ID{}, application.MediaUploadObservation{}, application.ErrJobOwnershipLost
	}

	if err != nil {
		return identifier.ID{}, application.MediaUploadObservation{}, fmt.Errorf("read media work: %w",
			connectionError{cause: err})
	}

	return mapMediaVerificationWork(row)
}

// Fail settles a known verification rejection under the exact active lease.
func (store *MediaJobStore) Fail(ctx context.Context, lease jobs.Lease) (bool, error) {
	params, err := store.fence(lease)
	if err != nil {
		return false, err
	}

	settled, err := sqlgen.New(store.manager.connection).FailMediaVerification(ctx, sqlgen.FailMediaVerificationParams{
		JobID: params.JobID, LeaseOwner: params.OwnerID, AttemptNumber: params.AttemptNumber,
	})
	if err != nil {
		return false, fmt.Errorf("fail media verification: %w", connectionError{cause: err})
	}

	return settled, nil
}

func (store *MediaJobStore) fence(lease jobs.Lease) (sqlgen.CompleteJobParams, error) {
	if store == nil || store.manager == nil || lease.Snapshot().Kind != jobs.VerifyMediaUpload {
		return sqlgen.CompleteJobParams{}, errJobLeaseOperation
	}

	return store.manager.fenceParameters(lease)
}

func mapMediaVerificationWork(row sqlgen.ReadMediaVerificationWorkRow) (
	identifier.ID, application.MediaUploadObservation, error,
) {
	upload, err := identifier.FromBytes(row.UploadID.Bytes)
	if err != nil || !row.UploadID.Valid || !upload.IsV7() {
		return identifier.ID{}, application.MediaUploadObservation{}, errJobLeaseOperation
	}

	observation := application.MediaUploadObservation{
		ByteLength: row.ObservedLength, ContentType: row.ObservedMime, ETag: row.ObjectEtag,
		Version: row.ObjectVersion, Checksum: [sha256.Size]byte{}, HasChecksum: len(row.ObservedChecksum) != 0,
	}

	if observation.HasChecksum && len(row.ObservedChecksum) != sha256.Size {
		return identifier.ID{}, application.MediaUploadObservation{}, errJobLeaseOperation
	}

	copy(observation.Checksum[:], row.ObservedChecksum)

	return upload, observation, nil
}
