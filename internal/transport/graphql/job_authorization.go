package graphql

import (
	"context"
	"errors"
	"fmt"
	"net/netip"
	"time"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identity"
)

// JobBudget consumes one command token for the authenticated request's socket peer.
type JobBudget func(peer netip.Addr, now time.Time) bool

var errJobQuota = errors.New("job submission quota exhausted")

type jobAuthorization struct {
	operation *operationAuthorization
}

func (authorization jobAuthorization) Require(
	ctx context.Context, capability identity.Capability,
) (application.Principal, error) {
	principal, err := authorization.operation.Require(ctx, capability)
	if err != nil {
		return principal, fmt.Errorf("authorize job: %w", err)
	}

	if !authorization.operation.jobBudget(authorization.operation.peer, time.Now()) {
		return application.Principal{}, errJobQuota
	}

	return principal, nil
}
