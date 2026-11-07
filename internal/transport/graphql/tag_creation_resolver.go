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

func (mutation *mutationResolver) CreateTag(
	ctx context.Context, input model.CreateTagInput,
) (model.CreateTagResult, error) {
	if mutation.tagCreation == nil {
		return nil, internalFaultError{}
	}

	request, invalid := parseTagCreation(input)
	if invalid != "" {
		return &model.TagCreationInvalidInput{Field: invalid}, nil
	}

	receipt, err := mutation.tagCreation.Create(ctx, currentAuthorization(ctx), request)

	switch {
	case err == nil:
		return &model.TagCreated{
			TagID: receipt.TagID.Bytes(), GlobalRevisionID: receipt.GlobalRevisionID.Bytes(),
			LocaleRevisionID: receipt.LocaleRevisionID.Bytes(),
		}, nil
	case errors.Is(err, application.ErrUnauthenticated):
		return &model.TagCreationRejected{Code: model.TagCreationRejectionCodeUnauthenticated}, nil
	case errors.Is(err, application.ErrForbidden):
		return &model.TagCreationRejected{Code: model.TagCreationRejectionCodeForbidden}, nil
	case errors.Is(err, application.ErrTagIdentifierTaken):
		return &model.TagCreationRejected{Code: model.TagCreationRejectionCodeIdentifierTaken}, nil
	case errors.Is(err, application.ErrCommandConflict):
		return &model.CommandConflict{Code: model.CommandConflictCodeCommandConflict}, nil
	default:
		return nil, fmt.Errorf("create tag: %w", err)
	}
}

func parseTagCreation(input model.CreateTagInput) (content.TagCreation, model.TagCreationInputField) {
	commandID, err := identifier.FromBytes(input.CommandID)
	if err != nil {
		return content.TagCreation{}, model.TagCreationInputFieldCommandID
	}

	tag, err := content.NewTagIdentifier(input.Identifier)
	if err != nil {
		return content.TagCreation{}, model.TagCreationInputFieldIdentifier
	}

	code := coreLocale(input.Locale)
	if code == "" {
		return content.TagCreation{}, model.TagCreationInputFieldLocale
	}

	translation, err := content.NewTagTranslation(code, input.Title)
	if err != nil {
		return content.TagCreation{}, model.TagCreationInputFieldTitle
	}

	request, err := content.NewTagCreation(commandID, tag, translation)
	if err != nil {
		return content.TagCreation{}, model.TagCreationInputFieldCommandID
	}

	return request, ""
}
