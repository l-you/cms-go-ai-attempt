package graphql

import (
	"context"
	"errors"
	"fmt"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/locale"
	"github.com/RevoTale/cms-go/internal/transport/graphql/model"
)

func (mutation *mutationResolver) EditExternalLinkTarget(
	ctx context.Context, input model.EditExternalLinkTargetInput,
) (model.ExternalLinkWriteResult, error) {
	target, invalid := parseExternalLinkRestoreTarget(input.Target)
	if invalid != "" {
		return invalidLinkWrite(model.ExternalLinkWriteInputField(invalid)), nil
	}

	if target.Locale != "" {
		return invalidLinkWrite(model.ExternalLinkWriteInputFieldLocale), nil
	}

	url, valid := externalLinkWriteURL(input.TargetURL, mutation.linkHostMapper)
	if !valid {
		return invalidLinkWrite(model.ExternalLinkWriteInputFieldTargetURL), nil
	}

	commandID, _ := identifier.FromBytes(input.CommandID)
	command, err := content.NewExternalLinkTargetEdit(commandID, target, url)

	return mutation.applyExternalLinkWrite(ctx, command, linkWriteCommandField(err), nil)
}

func (mutation *mutationResolver) EditExternalLinkTitle(
	ctx context.Context, input model.EditExternalLinkTitleInput,
) (model.ExternalLinkWriteResult, error) {
	target, invalid := parseExternalLinkRestoreTarget(input.Target)
	if invalid != "" {
		return invalidLinkWrite(model.ExternalLinkWriteInputField(invalid)), nil
	}

	if target.Locale == "" {
		return invalidLinkWrite(model.ExternalLinkWriteInputFieldLocale), nil
	}

	title, valid := externalLinkWriteTitle(target.Locale, input.Title)
	if !valid {
		return invalidLinkWrite(model.ExternalLinkWriteInputFieldTitle), nil
	}

	commandID, _ := identifier.FromBytes(input.CommandID)
	command, err := content.NewExternalLinkTitleEdit(commandID, target, title)

	return mutation.applyExternalLinkWrite(ctx, command, linkWriteCommandField(err), input.Target.Locale)
}

func (mutation *mutationResolver) AddExternalLinkLocale(
	ctx context.Context, input model.AddExternalLinkLocaleInput,
) (model.ExternalLinkWriteResult, error) {
	linkID, _ := identifier.FromBytes(input.LinkID)
	if !linkID.IsV7() {
		return invalidLinkWrite(model.ExternalLinkWriteInputFieldLinkID), nil
	}

	code := coreLocale(input.Locale)
	if code == "" {
		return invalidLinkWrite(model.ExternalLinkWriteInputFieldLocale), nil
	}

	title, valid := externalLinkWriteTitle(code, input.Title)
	if !valid {
		return invalidLinkWrite(model.ExternalLinkWriteInputFieldTitle), nil
	}

	commandID, _ := identifier.FromBytes(input.CommandID)
	command, err := content.NewExternalLinkLocaleAdd(commandID, linkID, title)

	return mutation.applyExternalLinkWrite(ctx, command, linkWriteCommandField(err), &input.Locale)
}

func (mutation *mutationResolver) RetireExternalLink(
	ctx context.Context, input model.RetireExternalLinkInput,
) (model.ExternalLinkWriteResult, error) {
	target, invalid := parseExternalLinkRestoreTarget(input.Target)
	if invalid != "" {
		return invalidLinkWrite(model.ExternalLinkWriteInputField(invalid)), nil
	}

	if target.Locale != "" {
		return invalidLinkWrite(model.ExternalLinkWriteInputFieldLocale), nil
	}

	commandID, _ := identifier.FromBytes(input.CommandID)
	command, err := content.NewExternalLinkRetire(commandID, target)

	return mutation.applyExternalLinkWrite(ctx, command, linkWriteCommandField(err), nil)
}

func invalidLinkWrite(field model.ExternalLinkWriteInputField) *model.ExternalLinkWriteInvalidInput {
	return &model.ExternalLinkWriteInvalidInput{Field: field}
}

func (mutation *mutationResolver) applyExternalLinkWrite(
	ctx context.Context, command content.ExternalLinkWrite, invalid model.ExternalLinkWriteInputField, code *model.Locale,
) (model.ExternalLinkWriteResult, error) {
	if mutation.linkWrite == nil {
		return nil, internalFaultError{}
	}

	if invalid != "" {
		return invalidLinkWrite(invalid), nil
	}

	receipt, err := mutation.linkWrite.Apply(ctx, currentAuthorization(ctx), command)
	if err == nil {
		return &model.ExternalLinkWritten{
			LinkID: receipt.LinkID.Bytes(), Locale: code, Head: wireExternalLinkHead(receipt.Head), Retired: receipt.Retired,
		}, nil
	}

	if errors.Is(err, application.ErrCommandConflict) {
		return &model.CommandConflict{Code: model.CommandConflictCodeCommandConflict}, nil
	}

	if stale, found := errors.AsType[application.ExternalLinkWriteStaleError](err); found {
		return &model.ExternalLinkWriteStale{Current: wireExternalLinkHead(stale.Current)}, nil
	}

	if rejection := externalLinkWriteRejection(err); rejection != "" {
		return &model.ExternalLinkWriteRejected{Code: rejection}, nil
	}

	return nil, fmt.Errorf("write external link: %w", err)
}

func externalLinkWriteURL(raw string, mapper application.ExternalLinkHostMapper) (content.ExternalLinkTarget, bool) {
	url, err := application.NormalizeExternalLinkTarget(raw, mapper)

	return url, err == nil
}

func externalLinkWriteTitle(code locale.Code, raw string) (content.ExternalLinkTranslation, bool) {
	title, err := content.NewExternalLinkTranslation(code, raw)

	return title, err == nil
}

func linkWriteCommandField(err error) model.ExternalLinkWriteInputField {
	if err != nil {
		return model.ExternalLinkWriteInputFieldCommandID
	}

	return ""
}

func externalLinkWriteRejection(err error) model.ExternalLinkWriteRejectionCode {
	switch {
	case errors.Is(err, application.ErrUnauthenticated):
		return model.ExternalLinkWriteRejectionCodeUnauthenticated
	case errors.Is(err, application.ErrForbidden):
		return model.ExternalLinkWriteRejectionCodeForbidden
	case errors.Is(err, application.ErrExternalLinkWriteNotFound):
		return model.ExternalLinkWriteRejectionCodeScopeNotFound
	case errors.Is(err, application.ErrExternalLinkWriteRetired):
		return model.ExternalLinkWriteRejectionCodeLinkRetired
	case errors.Is(err, application.ErrExternalLinkWriteLocaleDisabled):
		return model.ExternalLinkWriteRejectionCodeLocaleDisabled
	case errors.Is(err, application.ErrExternalLinkTargetTaken):
		return model.ExternalLinkWriteRejectionCodeTargetURLTaken
	case errors.Is(err, application.ErrExternalLinkReferenced):
		return model.ExternalLinkWriteRejectionCodeReferenced
	default:
		return ""
	}
}
