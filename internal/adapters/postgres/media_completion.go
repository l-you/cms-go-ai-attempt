package postgres

import (
	"context"
	"crypto/sha256"
	"fmt"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/jobs"
)

// CompleteMediaVerification registers verified media only after the owned statement commits.
func (manager *JobLeaseManager) CompleteMediaVerification(
	ctx context.Context, lease jobs.Lease, digest [sha256.Size]byte, width, height int32,
) (identifier.ID, error) {
	if manager == nil || lease.Snapshot().Kind != jobs.VerifyMediaUpload {
		return identifier.ID{}, errJobLeaseOperation
	}

	fence, err := manager.fenceParameters(lease)
	if err != nil {
		return identifier.ID{}, err
	}

	rowID, err := sqlgen.New(manager.connection).CompleteMediaVerification(ctx, sqlgen.CompleteMediaVerificationParams{
		JobID: fence.JobID, LeaseOwner: fence.OwnerID, AttemptNumber: fence.AttemptNumber,
		Digest: digest[:], Width: width, Height: height,
	})
	if err != nil {
		return identifier.ID{}, fmt.Errorf("complete media verification: %w", connectionError{cause: err})
	}

	if !rowID.Valid {
		return identifier.ID{}, application.ErrJobOwnershipLost
	}

	mediaID, err := identifier.FromBytes(rowID.Bytes)
	if err != nil || !mediaID.IsV7() {
		return identifier.ID{}, errJobLeaseOperation
	}

	return mediaID, nil
}
