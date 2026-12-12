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

func (mutation *mutationResolver) CreateExternalLink(
	ctx context.Context, input model.CreateExternalLinkInput,
) (model.CreateExternalLinkResult, error) {
	if mutation.linkCreation == nil || mutation.linkHostMapper == nil {
		return nil, internalFaultError{}
	}

	request, invalid := parseExternalLinkCreation(input, mutation.linkHostMapper)
	if invalid != "" {
		return &model.ExternalLinkCreationInvalidInput{Field: invalid}, nil
	}

	receipt, err := mutation.linkCreation.Create(ctx, currentAuthorization(ctx), request)

	switch {
	case err == nil:
		return &model.ExternalLinkCreated{
			ExternalLinkID: receipt.ExternalLinkID.Bytes(), GlobalRevisionID: receipt.GlobalRevisionID.Bytes(),
			LocaleRevisionID: receipt.LocaleRevisionID.Bytes(),
		}, nil
	case errors.Is(err, application.ErrUnauthenticated):
		return &model.ExternalLinkCreationRejected{Code: model.ExternalLinkCreationRejectionCodeUnauthenticated}, nil
	case errors.Is(err, application.ErrForbidden):
		return &model.ExternalLinkCreationRejected{Code: model.ExternalLinkCreationRejectionCodeForbidden}, nil
	case errors.Is(err, application.ErrExternalLinkTargetTaken):
		return &model.ExternalLinkCreationRejected{Code: model.ExternalLinkCreationRejectionCodeTargetURLTaken}, nil
	case errors.Is(err, application.ErrCommandConflict):
		return &model.CommandConflict{Code: model.CommandConflictCodeCommandConflict}, nil
	default:
		return nil, fmt.Errorf("create external link: %w", err)
	}
}

func parseExternalLinkCreation(
	input model.CreateExternalLinkInput, mapper application.ExternalLinkHostMapper,
) (content.ExternalLinkCreation, model.ExternalLinkCreationInputField) {
	commandID, err := identifier.FromBytes(input.CommandID)
	if err != nil {
		return content.ExternalLinkCreation{}, model.ExternalLinkCreationInputFieldCommandID
	}

	target, err := application.NormalizeExternalLinkTarget(input.TargetURL, mapper)
	if err != nil {
		return content.ExternalLinkCreation{}, model.ExternalLinkCreationInputFieldTargetURL
	}

	code := coreLocale(input.Locale)
	if code == "" {
		return content.ExternalLinkCreation{}, model.ExternalLinkCreationInputFieldLocale
	}

	translation, err := content.NewExternalLinkTranslation(code, input.Title)
	if err != nil {
		return content.ExternalLinkCreation{}, model.ExternalLinkCreationInputFieldTitle
	}

	request, err := content.NewExternalLinkCreation(commandID, target, translation)
	if err != nil {
		return content.ExternalLinkCreation{}, model.ExternalLinkCreationInputFieldCommandID
	}

	return request, ""
}
