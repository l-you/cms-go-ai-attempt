package application

import (
	"context"

	"github.com/RevoTale/cms-go/internal/core/identity"
)

func changeAuthority(
	ctx context.Context, transaction AuthorityTransaction, principal Principal, request identity.AuthorityChange,
) (AuthorityReceipt, error) {
	if transaction == nil {
		return AuthorityReceipt{}, errAuthorityConfiguration
	}

	err := ctx.Err()
	if err != nil {
		return AuthorityReceipt{}, authorityFailure(err)
	}

	actor, found, err := transaction.LockUser(ctx, principal.ID())
	if err != nil {
		return AuthorityReceipt{}, authorityFailure(err)
	}

	if !currentOwner(actor, found, principal.ID()) {
		return AuthorityReceipt{}, ErrForbidden
	}

	receipt, replay, err := transaction.FindAuthorityReceipt(ctx, actor.ID(), request)
	if err != nil {
		return AuthorityReceipt{}, authorityFailure(err)
	}

	if !replay {
		receipt, err = applyAuthorityChange(ctx, transaction, actor, principal, request)
		if err != nil {
			return AuthorityReceipt{}, authorityFailure(err)
		}
	}

	err = ctx.Err()
	if err != nil {
		return AuthorityReceipt{}, authorityFailure(err)
	}

	if !receipt.matches(request) {
		return AuthorityReceipt{}, errAuthorityConfiguration
	}

	return receipt, nil
}

func applyAuthorityChange(
	ctx context.Context, transaction AuthorityTransaction, actor identity.User,
	principal Principal, request identity.AuthorityChange,
) (AuthorityReceipt, error) {
	target := actor

	if request.TargetID() != actor.ID() {
		locked, found, err := transaction.LockUser(ctx, request.TargetID())
		if err != nil {
			return AuthorityReceipt{}, authorityFailure(err)
		}

		if !found || locked.ID() != request.TargetID() {
			return AuthorityReceipt{}, ErrAuthorityUserNotFound
		}

		target = locked
	}

	err := checkAuthorityChange(ctx, transaction, target, request)
	if err != nil {
		return AuthorityReceipt{}, err
	}

	audit := AuditContext{RequestID: principal.RequestID()}

	receipt, err := transaction.ApplyAuthorityChange(ctx, actor.ID(), audit, target, request)
	if err != nil {
		return AuthorityReceipt{}, authorityFailure(err)
	}

	return receipt, nil
}

func checkAuthorityChange(
	ctx context.Context, transaction AuthorityTransaction, target identity.User, request identity.AuthorityChange,
) error {
	err := ctx.Err()
	if err != nil {
		return authorityFailure(err)
	}

	if !target.Active() {
		return ErrAuthorityInactive
	}

	if request.Operation() == identity.ChangeUserRole && target.Role() == request.DesiredRole() {
		return ErrAuthorityUnchanged
	}

	if target.Role() != identity.Owner {
		return nil
	}

	exists, err := transaction.HasOtherActiveOwner(ctx, target.ID())
	if err != nil {
		return authorityFailure(err)
	}

	if !exists {
		return ErrLastActiveOwner
	}

	return nil
}
