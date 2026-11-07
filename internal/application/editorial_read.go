package application

import (
	"context"
	"fmt"

	"github.com/RevoTale/cms-go/internal/core/identity"
)

func requireEditorialRead(ctx context.Context, authorization Authorization) error {
	if authorization == nil {
		return errAuthConfiguration
	}

	_, err := authorization.Require(ctx, identity.ReadDrafts)
	if err != nil {
		return fmt.Errorf("authorize editorial read: %w", err)
	}

	return nil
}
