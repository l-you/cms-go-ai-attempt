package graphql

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/locale"
	"github.com/RevoTale/cms-go/internal/transport/graphql/model"
)

func (mutation *mutationResolver) AddAuthorTranslation(
	ctx context.Context, input model.AddAuthorTranslationInput,
) (model.AuthorTranslationResult, error) {
	command, invalid := parseAuthorTranslationAdd(input)
	if invalid != "" {
		return &model.AuthorTranslationInvalidInput{Field: invalid}, nil
	}

	return mutation.applyAuthorTranslation(ctx, command)
}

func (mutation *mutationResolver) EditAuthorTranslation(
	ctx context.Context, input model.EditAuthorTranslationInput,
) (model.AuthorTranslationResult, error) {
	command, invalid := parseAuthorTranslationEdit(input)
	if invalid != "" {
		return &model.AuthorTranslationInvalidInput{Field: invalid}, nil
	}

	return mutation.applyAuthorTranslation(ctx, command)
}

func (mutation *mutationResolver) RestoreAuthorTranslation(
	ctx context.Context, input model.RestoreAuthorTranslationInput,
) (model.AuthorTranslationResult, error) {
	command, invalid := parseAuthorTranslationRestore(input)
	if invalid != "" {
		return &model.AuthorTranslationInvalidInput{Field: invalid}, nil
	}

	return mutation.applyAuthorTranslation(ctx, command)
}

func parseAuthorTranslationAdd(input model.AddAuthorTranslationInput) (
	content.AuthorTranslationCommand, model.AuthorTranslationInputField,
) {
	commandID, err := identifier.FromBytes(input.CommandID)
	if err != nil {
		return content.AuthorTranslationCommand{}, model.AuthorTranslationInputFieldCommandID
	}

	authorID, err := identifier.FromBytes(input.AuthorID)
	if err != nil || !authorID.IsV7() {
		return content.AuthorTranslationCommand{}, model.AuthorTranslationInputFieldAuthorID
	}

	code := coreLocale(input.Locale)
	if code == "" {
		return content.AuthorTranslationCommand{}, model.AuthorTranslationInputFieldLocale
	}

	text, invalid := parseAuthorTranslationText(code, input.Name, input.Bio)
	if invalid != "" {
		return content.AuthorTranslationCommand{}, invalid
	}

	command, err := content.NewAuthorTranslationAdd(commandID, authorID, text)
	if err != nil {
		return content.AuthorTranslationCommand{}, model.AuthorTranslationInputFieldName
	}

	return command, ""
}

func parseAuthorTranslationEdit(input model.EditAuthorTranslationInput) (
	content.AuthorTranslationCommand, model.AuthorTranslationInputField,
) {
	commandID, err := identifier.FromBytes(input.CommandID)
	if err != nil {
		return content.AuthorTranslationCommand{}, model.AuthorTranslationInputFieldCommandID
	}

	target, invalid := parseAuthorTranslationTarget(input.Target)
	if invalid != "" {
		return content.AuthorTranslationCommand{}, invalid
	}

	text, invalid := parseAuthorTranslationText(target.Locale, input.Name, input.Bio)
	if invalid != "" {
		return content.AuthorTranslationCommand{}, invalid
	}

	command, err := content.NewAuthorTranslationEdit(commandID, target, text)
	if err != nil {
		return content.AuthorTranslationCommand{}, model.AuthorTranslationInputFieldName
	}

	return command, ""
}

func parseAuthorTranslationText(code locale.Code, name string, bio *string) (
	content.AuthorTranslation, model.AuthorTranslationInputField,
) {
	text, err := content.NewAuthorTranslation(code, name, bio)
	if errors.Is(err, content.ErrAuthorBiography) {
		return content.AuthorTranslation{}, model.AuthorTranslationInputFieldBio
	}

	if err != nil {
		return content.AuthorTranslation{}, model.AuthorTranslationInputFieldName
	}

	return text, ""
}

func parseAuthorTranslationRestore(input model.RestoreAuthorTranslationInput) (
	content.AuthorTranslationCommand, model.AuthorTranslationInputField,
) {
	commandID, err := identifier.FromBytes(input.CommandID)
	if err != nil {
		return content.AuthorTranslationCommand{}, model.AuthorTranslationInputFieldCommandID
	}

	target, invalid := parseAuthorTranslationTarget(input.Target)
	if invalid != "" {
		return content.AuthorTranslationCommand{}, invalid
	}

	sourceID, err := identifier.FromBytes(input.SourceRevisionID)
	if err != nil || !sourceID.IsV7() {
		return content.AuthorTranslationCommand{}, model.AuthorTranslationInputFieldSourceRevisionID
	}

	command, err := content.NewAuthorTranslationRestore(commandID, target, sourceID)
	if err != nil {
		return content.AuthorTranslationCommand{}, model.AuthorTranslationInputFieldSourceRevisionID
	}

	return command, ""
}

func parseAuthorTranslationTarget(input *model.AuthorTranslationTarget) (
	content.AuthorTranslationTarget, model.AuthorTranslationInputField,
) {
	var absent content.AuthorTranslationTarget

	if input == nil {
		return absent, model.AuthorTranslationInputFieldAuthorID
	}

	authorID, err := identifier.FromBytes(input.AuthorID)
	if err != nil || !authorID.IsV7() {
		return absent, model.AuthorTranslationInputFieldAuthorID
	}

	code := coreLocale(input.Locale)
	if code == "" {
		return absent, model.AuthorTranslationInputFieldLocale
	}

	revisionID, err := identifier.FromBytes(input.ExpectedRevisionID)
	if err != nil || !revisionID.IsV7() {
		return absent, model.AuthorTranslationInputFieldExpectedRevisionID
	}

	version, valid := parseAuthorExpectedVersion(input.ExpectedVersion)
	if !valid {
		return absent, model.AuthorTranslationInputFieldExpectedVersion
	}

	return content.AuthorTranslationTarget{
		AuthorID: authorID, Locale: code, ExpectedRevisionID: revisionID, ExpectedVersion: version,
	}, ""
}

func parseAuthorExpectedVersion(raw string) (int64, bool) {
	version, err := strconv.ParseInt(raw, 10, 64)

	return version, err == nil && version > 0 && strconv.FormatInt(version, 10) == raw
}

func (mutation *mutationResolver) applyAuthorTranslation(
	ctx context.Context, command content.AuthorTranslationCommand,
) (model.AuthorTranslationResult, error) {
	if mutation.authorTranslation == nil {
		return nil, internalFaultError{}
	}

	receipt, err := mutation.authorTranslation.Apply(ctx, currentAuthorization(ctx), command)

	switch {
	case err == nil:
		code, err := wireLocale(receipt.Locale)
		if err != nil {
			return nil, err
		}

		return &model.AuthorTranslationAccepted{
			AuthorID: receipt.AuthorID.Bytes(), Locale: code, Head: wireAuthorHead(receipt.Head),
		}, nil
	case errors.Is(err, application.ErrUnauthenticated):
		return &model.AuthorTranslationRejected{Code: model.AuthorTranslationRejectionCodeUnauthenticated}, nil
	case errors.Is(err, application.ErrForbidden):
		return &model.AuthorTranslationRejected{Code: model.AuthorTranslationRejectionCodeForbidden}, nil
	case errors.Is(err, application.ErrAuthorTranslationNotFound):
		return &model.AuthorTranslationRejected{Code: model.AuthorTranslationRejectionCodeTranslationNotFound}, nil
	case errors.Is(err, application.ErrAuthorTranslationSource):
		return &model.AuthorTranslationRejected{Code: model.AuthorTranslationRejectionCodeSourceNotFound}, nil
	case errors.Is(err, application.ErrCommandConflict):
		return &model.CommandConflict{Code: model.CommandConflictCodeCommandConflict}, nil
	}

	if stale, ok := errors.AsType[application.AuthorTranslationStaleError](err); ok {
		return &model.AuthorTranslationStale{Current: wireAuthorHead(stale.Current)}, nil
	}

	return nil, fmt.Errorf("write author translation: %w", err)
}
