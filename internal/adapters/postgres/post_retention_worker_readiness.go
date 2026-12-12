package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/core/jobs"
)

var errLocalWorkerAuthority = errors.New("database local worker role is not ready")

// LocalWorkerReadiness verifies the Atlas version and isolated worker privileges.
type LocalWorkerReadiness struct {
	schema  *Readiness
	queries *sqlgen.Queries
	kind    jobs.Kind
}

// NewPostRetentionWorkerReadiness binds read-only startup checks.
func NewPostRetentionWorkerReadiness(database sqlgen.DBTX) *LocalWorkerReadiness {
	return newLocalWorkerReadiness(database, jobs.PrunePostAutosaves)
}

// NewMediaWorkerReadiness checks the isolated media role.
func NewMediaWorkerReadiness(database sqlgen.DBTX) *LocalWorkerReadiness {
	return newLocalWorkerReadiness(database, jobs.VerifyMediaUpload)
}

func newLocalWorkerReadiness(database sqlgen.DBTX, kind jobs.Kind) *LocalWorkerReadiness {
	return &LocalWorkerReadiness{schema: NewReadiness(database), queries: sqlgen.New(database), kind: kind}
}

// Ready rejects missing grants, ownership, membership and privileges outside the selected worker role.
func (probe *LocalWorkerReadiness) Ready(ctx context.Context) error {
	err := probe.schema.Ready(ctx)
	if err != nil {
		return fmt.Errorf("check local worker schema: %w", err)
	}

	ready, err := probe.queries.LocalWorkerRoleReady(ctx, int16(probe.kind))
	if err != nil {
		return fmt.Errorf("check local worker authority: %w", connectionError{cause: err})
	}

	if !ready {
		return errLocalWorkerAuthority
	}

	return nil
}
