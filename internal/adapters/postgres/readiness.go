package postgres

import (
	"context"
	"fmt"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
)

// SchemaVersion is the latest required immutable Atlas migration; tests check it against filenames.
const SchemaVersion = "20261102000500"

// Readiness verifies expected revision and complete, error-free Atlas history.
type Readiness struct {
	queries *sqlgen.Queries
}

// NewReadiness uses existing storage without running migrations or contacting other services.
func NewReadiness(database sqlgen.DBTX) *Readiness {
	return &Readiness{queries: sqlgen.New(database)}
}

type schemaMismatchError struct{}

func (schemaMismatchError) Error() string { return "database schema is not ready" }

// Ready fails closed on missing/partial/unknown revisions and unavailable database sessions.
func (probe *Readiness) Ready(ctx context.Context) error {
	ready, err := probe.queries.SchemaReady(ctx, SchemaVersion)
	if err != nil {
		return fmt.Errorf("check database readiness: %w", connectionError{cause: err})
	}

	if !ready {
		return schemaMismatchError{}
	}

	return nil
}
