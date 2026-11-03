package postgres

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/identity"
)

func (transaction *provisionTransaction) AcceptProvision(
	ctx context.Context, actor identifier.ID, audit application.AuditContext, request identity.ProvisionRequest,
) (identifier.ID, error) {
	fingerprint, err := request.Fingerprint()
	if err != nil || !actor.IsV7() {
		return identifier.ID{}, errProvisionStore
	}

	parameters := sqlgen.ReadProvisionReceiptParams{
		ActorID:   pgtype.UUID{Bytes: actor.Bytes(), Valid: true},
		CommandID: pgtype.UUID{Bytes: request.CommandID().Bytes(), Valid: true},
	}

	row, err := transaction.queries.ReadProvisionReceipt(ctx, parameters)
	if err == nil {
		return provisionReceipt(row, fingerprint)
	}

	if !errors.Is(err, pgx.ErrNoRows) {
		return identifier.ID{}, fmt.Errorf("read provision receipt: %w", connectionError{cause: err})
	}

	err = transaction.queries.InsertProvisionKey(ctx, sqlgen.InsertProvisionKeyParams{
		ActorID: parameters.ActorID, CommandID: parameters.CommandID, RequestHash: fingerprint[:],
	})
	if err != nil {
		return identifier.ID{}, fmt.Errorf("insert provision key: %w", connectionError{cause: err})
	}

	return transaction.insertProvision(ctx, parameters, audit, request)
}

func provisionReceipt(row sqlgen.ReadProvisionReceiptRow, expected [32]byte) (identifier.ID, error) {
	if !bytes.Equal(row.RequestHash, expected[:]) {
		return identifier.ID{}, application.ErrCommandConflict
	}

	receipt, err := identifier.FromBytes(row.ResultJobID.Bytes)
	if err != nil || !row.ResultJobID.Valid || !receipt.IsV7() || row.CommandState != 2 {
		return identifier.ID{}, errProvisionStore
	}

	return receipt, nil
}

func (transaction *provisionTransaction) insertProvision(
	ctx context.Context, key sqlgen.ReadProvisionReceiptParams,
	audit application.AuditContext, request identity.ProvisionRequest,
) (identifier.ID, error) {
	jobID, err := identifier.NewV7(time.Now())
	if err != nil {
		return identifier.ID{}, fmt.Errorf("generate provision job ID: %w", err)
	}

	auditID, err := identifier.NewV7(time.Now())
	if err != nil {
		return identifier.ID{}, fmt.Errorf("generate provision audit ID: %w", err)
	}

	job := pgtype.UUID{Bytes: jobID.Bytes(), Valid: true}

	err = transaction.queries.InsertProvisionJob(ctx, sqlgen.InsertProvisionJobParams{
		JobID: job, ActorID: key.ActorID, Email: request.Email().String(), UserRole: int16(request.Role()),
	})
	if err != nil {
		return identifier.ID{}, provisionInsertError(err)
	}

	err = transaction.queries.InsertProvisionAudit(ctx, sqlgen.InsertProvisionAuditParams{
		AuditID: pgtype.UUID{Bytes: auditID.Bytes(), Valid: true},
		ActorID: key.ActorID, JobID: job, CommandID: key.CommandID,
		RequestID: audit.RequestID, UserRole: int16(request.Role()),
	})
	if err != nil {
		return identifier.ID{}, fmt.Errorf("insert provision audit: %w", connectionError{cause: err})
	}

	updated, err := transaction.queries.CompleteProvisionKey(ctx, sqlgen.CompleteProvisionKeyParams{
		ActorID: key.ActorID, CommandID: key.CommandID, JobID: job,
	})
	if err != nil {
		return identifier.ID{}, fmt.Errorf("complete provision key: %w", connectionError{cause: err})
	}

	if updated != 1 {
		return identifier.ID{}, errProvisionStore
	}

	return jobID, nil
}

func provisionInsertError(cause error) error {
	var databaseError *pgconn.PgError

	if errors.As(cause, &databaseError) && databaseError.Code == "23505" &&
		databaseError.ConstraintName == "jobs_active_semantic" {
		return errors.Join(application.ErrCommandConflict, connectionError{cause: cause})
	}

	return fmt.Errorf("insert provision job: %w", connectionError{cause: cause})
}
