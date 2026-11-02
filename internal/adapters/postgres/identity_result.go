package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/jobs"
)

var _ application.IdentityResultWriter = (*JobLeaseManager)(nil)

type identityApplyOutcome int16

const (
	identityLeaseLost       identityApplyOutcome = 1
	identityApplied         identityApplyOutcome = 2
	identityMappingConflict identityApplyOutcome = 3
)

// ApplyProvision commits mapping + retained success, never overwrites an existing authority row.
func (manager *JobLeaseManager) ApplyProvision(
	ctx context.Context, lease jobs.Lease, input jobs.ProvisionIdentityInput, identityID identifier.ID,
) (bool, error) {
	fence, err := manager.fenceParameters(lease)
	if err != nil {
		return false, err
	}

	_, err = jobs.NewProvisionIdentityCommand(input)
	if err != nil || !identityID.Valid() {
		return false, errIdentityJob
	}

	if lease.Snapshot().Kind != jobs.ProvisionIdentity {
		return false, nil
	}

	parameters := sqlgen.ApplyProvisionIdentityResultParams{
		JobID: fence.JobID, OwnerID: fence.OwnerID, AttemptNumber: fence.AttemptNumber,
		CommandID: pgtype.UUID{Bytes: input.CommandID.Bytes(), Valid: true},
		Email:     input.Email.String(), UserRole: int16(input.Role),
		IdentityID: pgtype.UUID{Bytes: identityID.Bytes(), Valid: true},
	}

	outcome, err := sqlgen.New(manager.connection).ApplyProvisionIdentityResult(ctx, parameters)
	if err != nil {
		return false, fmt.Errorf("apply identity result: %w", connectionError{cause: err})
	}

	switch identityApplyOutcome(outcome) {
	case identityLeaseLost:
		return false, nil
	case identityApplied:
		return true, nil
	case identityMappingConflict:
		return false, application.ErrIdentityMappingConflict
	default:
		return false, errIdentityJob
	}
}
