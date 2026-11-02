package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/identity"
	"github.com/RevoTale/cms-go/internal/core/jobs"
)

var errIdentityJob = errors.New("invalid persisted identity job input")

var _ application.IdentityJobReader = (*JobLeaseManager)(nil)

// ReadIdentity returns immutable input, never dispatch permission or current expiry proof.
func (manager *JobLeaseManager) ReadIdentity(
	ctx context.Context, lease jobs.Lease,
) (jobs.IdentityCommand, bool, error) {
	fence, err := manager.fenceParameters(lease)
	if err != nil {
		return jobs.IdentityCommand{}, false, err
	}

	parameters := sqlgen.ReadProvisionIdentityJobParams{
		JobID: fence.JobID, OwnerID: fence.OwnerID, AttemptNumber: fence.AttemptNumber,
	}
	if lease.Snapshot().Kind == jobs.ProvisionIdentity {
		return manager.readProvisionInput(ctx, parameters)
	}

	if lease.Snapshot().Kind != jobs.DeactivateIdentity {
		return jobs.IdentityCommand{}, false, errIdentityJob
	}

	return manager.readDeactivateInput(ctx, sqlgen.ReadDeactivateIdentityJobParams(parameters))
}

func (manager *JobLeaseManager) readProvisionInput(
	ctx context.Context, parameters sqlgen.ReadProvisionIdentityJobParams,
) (jobs.IdentityCommand, bool, error) {
	row, err := sqlgen.New(manager.connection).ReadProvisionIdentityJob(ctx, parameters)
	if errors.Is(err, pgx.ErrNoRows) {
		return jobs.IdentityCommand{}, false, nil
	}

	if err != nil {
		return jobs.IdentityCommand{}, false, fmt.Errorf("read provision input: %w", connectionError{cause: err})
	}

	command, err := mapProvisionInput(row)
	if err != nil {
		return jobs.IdentityCommand{}, false, err
	}

	return command, true, nil
}

func (manager *JobLeaseManager) readDeactivateInput(
	ctx context.Context, parameters sqlgen.ReadDeactivateIdentityJobParams,
) (jobs.IdentityCommand, bool, error) {
	row, err := sqlgen.New(manager.connection).ReadDeactivateIdentityJob(ctx, parameters)
	if errors.Is(err, pgx.ErrNoRows) {
		return jobs.IdentityCommand{}, false, nil
	}

	if err != nil {
		return jobs.IdentityCommand{}, false, fmt.Errorf("read deactivate input: %w", connectionError{cause: err})
	}

	identityID, err := identifier.FromBytes(row.Bytes)
	if err != nil || !row.Valid {
		return jobs.IdentityCommand{}, false, errIdentityJob
	}

	command, err := jobs.NewDeactivateIdentityCommand(identityID)
	if err != nil {
		return jobs.IdentityCommand{}, false, errIdentityJob
	}

	return command, true, nil
}

func mapProvisionInput(row sqlgen.ReadProvisionIdentityJobRow) (jobs.IdentityCommand, error) {
	commandID, err := identifier.FromBytes(row.CommandID.Bytes)
	if err != nil || !row.CommandID.Valid {
		return jobs.IdentityCommand{}, errIdentityJob
	}

	email, err := identity.ParseEmail(row.Email)
	if err != nil || email.String() != row.Email {
		return jobs.IdentityCommand{}, errIdentityJob
	}

	role, err := identity.ParseRole(row.UserRole)
	if err != nil {
		return jobs.IdentityCommand{}, errIdentityJob
	}

	command, err := jobs.NewProvisionIdentityCommand(jobs.ProvisionIdentityInput{
		CommandID: commandID, Email: email, Role: role,
	})
	if err != nil {
		return jobs.IdentityCommand{}, errIdentityJob
	}

	return command, nil
}
