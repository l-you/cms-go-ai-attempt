package graphql

import (
	"context"
	"errors"
	"fmt"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/identity"
	"github.com/RevoTale/cms-go/internal/transport/graphql/generated"
	"github.com/RevoTale/cms-go/internal/transport/graphql/model"
)

func (root *resolver) Mutation() generated.MutationResolver {
	return &mutationResolver{
		provisioning: root.provisioning, authority: root.authority, authorCreation: root.authorCreation,
		authorTranslation: root.authorTranslation, authorShared: root.authorShared,
		tagCreation: root.tagCreation, tagWrites: root.tagWrites,
	}
}

type mutationResolver struct {
	provisioning      *application.Provisioning
	authority         *application.AuthorityManagement
	authorCreation    *application.AuthorCreationService
	authorTranslation *application.AuthorTranslationService
	authorShared      *application.AuthorSharedService
	tagCreation       *application.TagCreationService
	tagWrites         *application.TagWriteService
}

func (mutation *mutationResolver) ProvisionIdentity(
	ctx context.Context, input model.ProvisionIdentityInput,
) (model.ProvisionIdentityResult, error) {
	if mutation.provisioning == nil {
		return nil, internalFaultError{}
	}

	request, invalid := parseProvisionInput(input)
	if invalid != "" {
		return &model.ProvisionInvalidInput{Field: invalid}, nil
	}

	receipt, err := mutation.provisioning.Provision(ctx, jobAuthorization{operation: currentAuthorization(ctx)}, request)

	switch {
	case err == nil:
		return &model.ProvisionAccepted{JobID: receipt.Bytes()}, nil
	case errors.Is(err, application.ErrForbidden):
		return &model.ProvisionDenied{Code: model.ProvisionDenialCodeForbidden}, nil
	case errors.Is(err, application.ErrUnauthenticated):
		return &model.ProvisionDenied{Code: model.ProvisionDenialCodeUnauthenticated}, nil
	case errors.Is(err, application.ErrCommandConflict):
		return &model.CommandConflict{Code: model.CommandConflictCodeCommandConflict}, nil
	default:
		return nil, fmt.Errorf("provision identity: %w", err)
	}
}

func parseProvisionInput(input model.ProvisionIdentityInput) (identity.ProvisionRequest, model.ProvisionInputField) {
	command, err := identifier.FromBytes(input.CommandID)
	if err != nil {
		return identity.ProvisionRequest{}, model.ProvisionInputFieldCommandID
	}

	role := parseUserRole(input.Role)
	if !role.Valid() {
		return identity.ProvisionRequest{}, model.ProvisionInputFieldRole
	}

	request, err := identity.NewProvisionRequest(command, input.Email, role)
	if err != nil {
		return identity.ProvisionRequest{}, model.ProvisionInputFieldEmail
	}

	return request, ""
}

func parseUserRole(role model.UserRole) identity.Role {
	switch role {
	case model.UserRoleOwner:
		return identity.Owner
	case model.UserRoleEditor:
		return identity.Editor
	default:
		return 0
	}
}
