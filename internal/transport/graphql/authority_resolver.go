package graphql

import (
	"context"
	"errors"
	"fmt"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/identity"
	"github.com/RevoTale/cms-go/internal/transport/graphql/model"
)

func (mutation *mutationResolver) DisableUser(
	ctx context.Context, input model.DisableUserInput,
) (model.DisableUserResult, error) {
	if mutation.authority == nil {
		return nil, internalFaultError{}
	}

	command, target, invalid := parseAuthorityIDs(input.CommandID, input.UserID)
	if invalid != nil {
		return invalid, nil
	}

	request, err := identity.NewDisableUserRequest(command, target)
	if err != nil {
		return nil, fmt.Errorf("prepare disable user: %w", err)
	}

	receipt, err := mutation.authority.Change(ctx, jobAuthorization{operation: currentAuthorization(ctx)}, request)
	if err == nil {
		return &model.UserDisabled{UserID: receipt.UserID.Bytes(), JobID: receipt.JobID.Bytes()}, nil
	}

	denial := authorityDenial(err)
	if denial != nil {
		return denial, nil
	}

	if errors.Is(err, application.ErrCommandConflict) {
		return &model.CommandConflict{Code: model.CommandConflictCodeCommandConflict}, nil
	}

	return nil, fmt.Errorf("change user authority: %w", err)
}

func (mutation *mutationResolver) ChangeUserRole(
	ctx context.Context, input model.ChangeUserRoleInput,
) (model.ChangeUserRoleResult, error) {
	if mutation.authority == nil {
		return nil, internalFaultError{}
	}

	command, target, invalid := parseAuthorityIDs(input.CommandID, input.UserID)
	if invalid != nil {
		return invalid, nil
	}

	role := parseUserRole(input.Role)
	if !role.Valid() {
		return &model.AuthorityInvalidInput{Field: model.AuthorityInputFieldRole}, nil
	}

	request, err := identity.NewChangeUserRoleRequest(command, target, role)
	if err != nil {
		return nil, fmt.Errorf("prepare change user role: %w", err)
	}

	receipt, err := mutation.authority.Change(ctx, currentAuthorization(ctx), request)
	if err == nil {
		return &model.UserRoleChanged{UserID: receipt.UserID.Bytes()}, nil
	}

	denial := authorityDenial(err)
	if denial != nil {
		return denial, nil
	}

	if errors.Is(err, application.ErrCommandConflict) {
		return &model.CommandConflict{Code: model.CommandConflictCodeCommandConflict}, nil
	}

	return nil, fmt.Errorf("change user authority: %w", err)
}

func parseAuthorityIDs(commandBytes, targetBytes [16]byte) (
	identifier.ID, identifier.ID, *model.AuthorityInvalidInput,
) {
	command, err := identifier.FromBytes(commandBytes)
	if err != nil {
		return identifier.ID{}, identifier.ID{}, &model.AuthorityInvalidInput{Field: model.AuthorityInputFieldCommandID}
	}

	target, err := identifier.FromBytes(targetBytes)
	if err != nil || !target.IsV7() {
		return identifier.ID{}, identifier.ID{}, &model.AuthorityInvalidInput{Field: model.AuthorityInputFieldUserID}
	}

	return command, target, nil
}

func authorityDenial(cause error) *model.AuthorityDenied {
	switch {
	case errors.Is(cause, application.ErrUnauthenticated):
		return &model.AuthorityDenied{Code: model.AuthorityDenialCodeUnauthenticated}
	case errors.Is(cause, application.ErrForbidden):
		return &model.AuthorityDenied{Code: model.AuthorityDenialCodeForbidden}
	case errors.Is(cause, application.ErrAuthorityUserNotFound):
		return &model.AuthorityDenied{Code: model.AuthorityDenialCodeUserNotFound}
	case errors.Is(cause, application.ErrAuthorityInactive):
		return &model.AuthorityDenied{Code: model.AuthorityDenialCodeUserInactive}
	case errors.Is(cause, application.ErrAuthorityUnchanged):
		return &model.AuthorityDenied{Code: model.AuthorityDenialCodeRoleUnchanged}
	case errors.Is(cause, application.ErrLastActiveOwner):
		return &model.AuthorityDenied{Code: model.AuthorityDenialCodeLastActiveOwner}
	default:
		return nil
	}
}
