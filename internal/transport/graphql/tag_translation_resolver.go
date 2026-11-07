package graphql

import (
	"context"

	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/transport/graphql/model"
)

func (mutation *mutationResolver) EditTagTitle(
	ctx context.Context, input model.EditTagTitleInput,
) (model.TagWriteResult, error) {
	commandID, target, invalid := parseTagTranslationTarget(input.CommandID, input.Target)
	if invalid != "" {
		return &model.TagWriteInvalidInput{Field: invalid}, nil
	}

	text, valid := parseTagText(target.Locale, input.Title)
	if !valid {
		return &model.TagWriteInvalidInput{Field: model.TagWriteInputFieldTitle}, nil
	}

	command, err := content.NewTagTitleEdit(commandID, target, text)

	return mutation.applyTagWrite(ctx, command, err)
}

func (mutation *mutationResolver) AddTagLocale(
	ctx context.Context, input model.AddTagLocaleInput,
) (model.TagWriteResult, error) {
	commandID, valid := parseTagCommandID(input.CommandID)
	if !valid {
		return &model.TagWriteInvalidInput{Field: model.TagWriteInputFieldCommandID}, nil
	}

	tagID, valid := parseAuthorRevisionID(input.TagID)
	if !valid {
		return &model.TagWriteInvalidInput{Field: model.TagWriteInputFieldTagID}, nil
	}

	code := coreLocale(input.Locale)
	if code == "" {
		return &model.TagWriteInvalidInput{Field: model.TagWriteInputFieldLocale}, nil
	}

	text, valid := parseTagText(code, input.Title)
	if !valid {
		return &model.TagWriteInvalidInput{Field: model.TagWriteInputFieldTitle}, nil
	}

	command, err := content.NewTagLocaleAdd(commandID, tagID, text)

	return mutation.applyTagWrite(ctx, command, err)
}

func (mutation *mutationResolver) RestoreTagTranslation(
	ctx context.Context, input model.RestoreTagTranslationInput,
) (model.TagWriteResult, error) {
	commandID, target, invalid := parseTagTranslationTarget(input.CommandID, input.Target)
	if invalid != "" {
		return &model.TagWriteInvalidInput{Field: invalid}, nil
	}

	source, valid := parseAuthorRevisionID(input.SourceRevisionID)
	if !valid {
		return &model.TagWriteInvalidInput{Field: model.TagWriteInputFieldSourceRevisionID}, nil
	}

	command, err := content.NewTagRestore(commandID, target, source)

	return mutation.applyTagWrite(ctx, command, err)
}
