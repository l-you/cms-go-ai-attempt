package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/identity"
)

func (transaction *authorityTransaction) ApplyAuthorityChange(
	ctx context.Context, actor identifier.ID, audit application.AuditContext,
	target identity.User, request identity.AuthorityChange,
) (application.AuthorityReceipt, error) {
	fingerprint, err := request.Fingerprint()
	if err != nil || !actor.IsV7() || target.ID() != request.TargetID() {
		return application.AuthorityReceipt{}, errAuthorityStore
	}

	key := sqlgen.InsertAuthorityKeyParams{
		ActorID:       pgtype.UUID{Bytes: actor.Bytes(), Valid: true},
		OperationCode: int16(request.Operation()),
		CommandID:     pgtype.UUID{Bytes: request.CommandID().Bytes(), Valid: true},
		RequestHash:   fingerprint[:],
	}

	err = transaction.queries.InsertAuthorityKey(ctx, key)
	if err != nil {
		return application.AuthorityReceipt{}, fmt.Errorf("insert authority key: %w", connectionError{cause: err})
	}

	receipt := application.AuthorityReceipt{UserID: target.ID(), JobID: identifier.ID{}}

	active, role := true, request.DesiredRole()
	if request.Operation() == identity.DisableUser {
		active, role = false, target.Role()

		receipt.JobID, err = transaction.insertDeactivation(ctx, key.ActorID, target.IdentityID())
		if err != nil {
			return application.AuthorityReceipt{}, err
		}
	}

	updated, err := transaction.queries.ApplyLocalAuthority(ctx, sqlgen.ApplyLocalAuthorityParams{
		Active: active, UserRole: int16(role), TargetID: pgtype.UUID{Bytes: target.ID().Bytes(), Valid: true},
	})
	if err != nil {
		return application.AuthorityReceipt{}, fmt.Errorf("update local authority: %w", connectionError{cause: err})
	}

	if updated != 1 {
		return application.AuthorityReceipt{}, errAuthorityStore
	}

	err = transaction.finishAuthority(ctx, key, audit, receipt, role)
	if err != nil {
		return application.AuthorityReceipt{}, err
	}

	return receipt, nil
}

func (transaction *authorityTransaction) insertDeactivation(
	ctx context.Context, actor pgtype.UUID, external identifier.ID,
) (identifier.ID, error) {
	jobID, err := identifier.NewV7(time.Now())
	if err != nil {
		return identifier.ID{}, fmt.Errorf("generate deactivation job ID: %w", err)
	}

	err = transaction.queries.InsertDeactivationJob(ctx, sqlgen.InsertDeactivationJobParams{
		JobID: pgtype.UUID{Bytes: jobID.Bytes(), Valid: true}, ActorID: actor,
		ExternalID: pgtype.UUID{Bytes: external.Bytes(), Valid: true},
	})
	if err != nil {
		return identifier.ID{}, provisionInsertError(err)
	}

	return jobID, nil
}

func (transaction *authorityTransaction) finishAuthority(
	ctx context.Context, key sqlgen.InsertAuthorityKeyParams, audit application.AuditContext,
	receipt application.AuthorityReceipt, role identity.Role,
) error {
	auditID, err := identifier.NewV7(time.Now())
	if err != nil {
		return fmt.Errorf("generate authority audit ID: %w", err)
	}

	target := pgtype.UUID{Bytes: receipt.UserID.Bytes(), Valid: true}
	job := pgtype.UUID{Bytes: receipt.JobID.Bytes(), Valid: receipt.JobID.IsV7()}

	err = transaction.queries.InsertAuthorityAudit(ctx, sqlgen.InsertAuthorityAuditParams{
		AuditID: pgtype.UUID{Bytes: auditID.Bytes(), Valid: true}, ActorID: key.ActorID,
		OperationCode: key.OperationCode, JobID: job, TargetID: target, CommandID: key.CommandID,
		RequestID: audit.RequestID, UserRole: int16(role),
	})
	if err != nil {
		return fmt.Errorf("insert authority audit: %w", connectionError{cause: err})
	}

	updated, err := transaction.queries.CompleteAuthorityKey(ctx, sqlgen.CompleteAuthorityKeyParams{
		ActorID: key.ActorID, OperationCode: key.OperationCode, CommandID: key.CommandID, JobID: job, TargetID: target,
	})
	if err != nil {
		return fmt.Errorf("complete authority key: %w", connectionError{cause: err})
	}

	if updated != 1 {
		return errAuthorityStore
	}

	return nil
}
