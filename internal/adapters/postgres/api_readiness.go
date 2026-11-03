package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
)

var errAPIAuthority = errors.New("database API role is not ready")

// APIReadiness verifies the schema revision and effective command-acceptance permissions without writes.
type APIReadiness struct {
	schema  *Readiness
	queries *sqlgen.Queries
}

// NewAPIReadiness binds the read-only authority probe; it never provisions or reconciles grants.
func NewAPIReadiness(database sqlgen.DBTX) *APIReadiness {
	return &APIReadiness{schema: NewReadiness(database), queries: sqlgen.New(database)}
}

// Ready refuses privileged, owning, incomplete, overbroad or assumed-role sessions.
func (probe *APIReadiness) Ready(ctx context.Context) error {
	err := probe.schema.Ready(ctx)
	if err != nil {
		return fmt.Errorf("check API schema: %w", err)
	}

	ready, err := probe.queries.APIRoleReady(ctx)
	if err != nil {
		return fmt.Errorf("check API authority: %w", connectionError{cause: err})
	}

	if !ready {
		return errAPIAuthority
	}

	return nil
}
