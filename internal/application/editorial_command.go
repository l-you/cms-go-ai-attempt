package application

import (
	"context"
	"errors"
	"fmt"

	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/identity"
)

type editorialActorLocker interface {
	LockActor(ctx context.Context, actor identifier.ID) (identity.User, bool, error)
}

var errEditorialCommandConfiguration = errors.New("invalid editorial command authorization or actor locker")

func lockEditorialActor(
	ctx context.Context, locker editorialActorLocker, expected identifier.ID,
) (identifier.ID, error) {
	return lockCommandActor(ctx, locker, expected, identity.EditContent)
}

func lockCommandActor(
	ctx context.Context, locker editorialActorLocker, expected identifier.ID, capability identity.Capability,
) (identifier.ID, error) {
	if locker == nil {
		return identifier.ID{}, errEditorialCommandConfiguration
	}

	err := localCommandContext(ctx)
	if err != nil {
		return identifier.ID{}, err
	}

	actor, found, err := locker.LockActor(ctx, expected)
	if err != nil {
		return identifier.ID{}, fmt.Errorf("lock editorial command actor: %w", err)
	}

	err = localCommandContext(ctx)
	if err != nil {
		return identifier.ID{}, err
	}

	if !found || actor.ID() != expected || !actor.Active() || !actor.Role().Allows(capability) {
		return identifier.ID{}, ErrForbidden
	}

	return actor.ID(), nil
}

func prepareEditorialCommand(
	ctx context.Context, authorization Authorization, fingerprint func() ([32]byte, error), invalid error,
) (Principal, [32]byte, error) {
	err := localCommandContext(ctx)
	if err != nil {
		return Principal{}, [32]byte{}, err
	}

	digest, err := fingerprint()
	if err != nil {
		return Principal{}, [32]byte{}, invalid
	}

	principal, err := editorialPrincipal(ctx, authorization)

	return principal, digest, err
}

func editorialPrincipal(ctx context.Context, authorization Authorization) (Principal, error) {
	if authorization == nil {
		return Principal{}, errEditorialCommandConfiguration
	}

	principal, err := authorization.Require(ctx, identity.EditContent)
	if err != nil {
		return Principal{}, fmt.Errorf("authorize editorial command: %w", err)
	}

	if !principal.Role().Allows(identity.EditContent) {
		return Principal{}, ErrForbidden
	}

	if !principal.ID().IsV7() || principal.RequestID() == "" || len(principal.RequestID()) > maximumAuditRequestIDBytes {
		return Principal{}, errEditorialCommandConfiguration
	}

	return principal, nil
}
