package application

import (
	"context"
	"errors"
	"fmt"

	"github.com/RevoTale/cms-go/internal/core/identity"
)

// Authorization enforces every capability against a request-scoped authenticated principal.
type Authorization interface {
	Require(ctx context.Context, capability identity.Capability) (Principal, error)
}

// CurrentViewer distinguishes absent identity from infrastructure failure with an explicit presence flag.
func CurrentViewer(ctx context.Context, authorization Authorization) (Principal, bool, error) {
	var absent Principal

	if authorization == nil {
		return absent, false, errAuthConfiguration
	}

	principal, err := authorization.Require(ctx, identity.ReadSelf)
	if errors.Is(err, ErrUnauthenticated) {
		return absent, false, nil
	}

	if err != nil {
		return absent, false, fmt.Errorf("read current principal: %w", err)
	}

	return principal, true, nil
}
