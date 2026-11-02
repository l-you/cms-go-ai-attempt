package application

import (
	"context"
	"errors"

	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/jobs"
)

// ErrIdentityMappingConflict preserves existing local authority when email/identity is already mapped.
var ErrIdentityMappingConflict = errors.New("identity result conflicts with existing CMS mapping")

// IdentityResultWriter applies validated provider facts and closes storage success atomically.
// The application owns provider verification; no network call belongs in this storage command.
type IdentityResultWriter interface {
	ApplyProvision(
		ctx context.Context, lease jobs.Lease, input jobs.ProvisionIdentityInput, identityID identifier.ID,
	) (bool, error)
}
