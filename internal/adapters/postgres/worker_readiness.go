package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
)

var errIdentityWorkerAuthority = errors.New("database worker role is not ready")

// IdentityWorkerReadiness checks schema and effective runtime capabilities without changing them.
type IdentityWorkerReadiness struct {
	schema  *Readiness
	queries *sqlgen.Queries
}

// NewIdentityWorkerReadiness binds only read-only startup checks.
func NewIdentityWorkerReadiness(database sqlgen.DBTX) *IdentityWorkerReadiness {
	return &IdentityWorkerReadiness{schema: NewReadiness(database), queries: sqlgen.New(database)}
}

// Ready refuses administrative, owning, overbroad or incomplete worker credentials.
func (probe *IdentityWorkerReadiness) Ready(ctx context.Context) error {
	err := probe.schema.Ready(ctx)
	if err != nil {
		return fmt.Errorf("check worker schema: %w", err)
	}

	ready, err := probe.queries.IdentityWorkerRoleReady(ctx)
	if err != nil {
		return fmt.Errorf("check worker authority: %w", connectionError{cause: err})
	}

	if !ready {
		return errIdentityWorkerAuthority
	}

	return nil
}
