package graphql

import (
	"context"
	"errors"
	"fmt"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/transport/graphql/model"
)

func (mutation *mutationResolver) CreateAuthor(
	ctx context.Context, input model.CreateAuthorInput,
) (model.CreateAuthorResult, error) {
	if mutation.authorCreation == nil {
		return nil, internalFaultError{}
	}

	request, invalid := parseAuthorCreation(input)
	if invalid != "" {
		return &model.AuthorCreationInvalidInput{Field: invalid}, nil
	}

	receipt, err := mutation.authorCreation.Create(ctx, currentAuthorization(ctx), request)

	switch {
	case err == nil:
		return &model.AuthorCreated{
			AuthorID: receipt.AuthorID.Bytes(), GlobalRevisionID: receipt.GlobalRevisionID.Bytes(),
			LocaleRevisionID: receipt.LocaleRevisionID.Bytes(),
		}, nil
	case errors.Is(err, application.ErrUnauthenticated):
		return &model.AuthorCreationRejected{Code: model.AuthorCreationRejectionCodeUnauthenticated}, nil
	case errors.Is(err, application.ErrForbidden):
		return &model.AuthorCreationRejected{Code: model.AuthorCreationRejectionCodeForbidden}, nil
	case errors.Is(err, application.ErrAuthorSlugTaken):
		return &model.AuthorCreationRejected{Code: model.AuthorCreationRejectionCodeSlugTaken}, nil
	case errors.Is(err, application.ErrAuthorReferenceUnavailable):
		return &model.AuthorCreationRejected{Code: model.AuthorCreationRejectionCodeReferenceUnavailable}, nil
	case errors.Is(err, application.ErrCommandConflict):
		return &model.CommandConflict{Code: model.CommandConflictCodeCommandConflict}, nil
	default:
		return nil, fmt.Errorf("create author: %w", err)
	}
}

func parseAuthorCreation(input model.CreateAuthorInput) (content.AuthorCreation, model.AuthorCreationInputField) {
	command, err := identifier.FromBytes(input.CommandID)
	if err != nil {
		return content.AuthorCreation{}, model.AuthorCreationInputFieldCommandID
	}

	profile, invalid := parseAuthorProfile(input.Slug, input.UserID, (*[16]byte)(input.AvatarID))
	if invalid != "" {
		return content.AuthorCreation{}, invalid
	}

	code := coreLocale(input.Locale)
	if code == "" {
		return content.AuthorCreation{}, model.AuthorCreationInputFieldLocale
	}

	translation, err := content.NewAuthorTranslation(code, input.Name, input.Bio)
	if errors.Is(err, content.ErrAuthorBiography) {
		return content.AuthorCreation{}, model.AuthorCreationInputFieldBio
	}

	if err != nil {
		return content.AuthorCreation{}, model.AuthorCreationInputFieldName
	}

	request, err := content.NewAuthorCreation(command, profile, translation)
	if err != nil {
		return content.AuthorCreation{}, model.AuthorCreationInputFieldCommandID
	}

	return request, ""
}

func parseAuthorProfile(
	slug string, userID [16]byte, avatarID *[16]byte,
) (content.AuthorProfile, model.AuthorCreationInputField) {
	user, err := identifier.FromBytes(userID)
	if err != nil {
		return content.AuthorProfile{}, model.AuthorCreationInputFieldUserID
	}

	var avatar identifier.ID

	if avatarID != nil {
		avatar, err = identifier.FromBytes(*avatarID)
		if err != nil {
			return content.AuthorProfile{}, model.AuthorCreationInputFieldAvatarID
		}
	}

	profile, err := content.NewAuthorProfile(slug, user, avatar)

	switch {
	case errors.Is(err, content.ErrAuthorUser):
		return content.AuthorProfile{}, model.AuthorCreationInputFieldUserID
	case errors.Is(err, content.ErrAuthorAvatar):
		return content.AuthorProfile{}, model.AuthorCreationInputFieldAvatarID
	case err != nil:
		return content.AuthorProfile{}, model.AuthorCreationInputFieldSlug
	default:
		return profile, ""
	}
}
