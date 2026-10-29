package graphql

import (
	"context"
	"fmt"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identity"
	"github.com/RevoTale/cms-go/internal/transport/graphql/model"
)

func (*queryResolver) Viewer(ctx context.Context) (*model.Viewer, error) {
	principal, found, err := application.CurrentViewer(ctx, currentAuthorization(ctx))
	if err != nil {
		return nil, fmt.Errorf("query current viewer: %w", err)
	}

	var viewer *model.Viewer

	if found {
		role, err := wireRole(principal.Role())
		if err != nil {
			return nil, err
		}

		viewer = &model.Viewer{ID: principal.ID().Bytes(), Role: role}
	}

	return viewer, nil
}

type unknownRoleError struct{}

func (unknownRoleError) Error() string { return "unsupported role mapping" }

func wireRole(role identity.Role) (model.UserRole, error) {
	switch role {
	case identity.Owner:
		return model.UserRoleOwner, nil
	case identity.Editor:
		return model.UserRoleEditor, nil
	default:
		return "", unknownRoleError{}
	}
}
