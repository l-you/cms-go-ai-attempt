package graphql

import (
	"context"

	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/transport/graphql/model"
)

func (mutation *mutationResolver) EditTagIdentifier(
	ctx context.Context, input model.EditTagIdentifierInput,
) (model.TagWriteResult, error) {
	commandID, target, invalid := parseTagSharedTarget(input.CommandID, input.Target)
	if invalid != "" {
		return &model.TagWriteInvalidInput{Field: invalid}, nil
	}

	name, valid := parseTagIdentifier(input.Identifier)
	if !valid {
		return &model.TagWriteInvalidInput{Field: model.TagWriteInputFieldIdentifier}, nil
	}

	command, err := content.NewTagIdentifierEdit(commandID, target, name)

	return mutation.applyTagWrite(ctx, command, err)
}

func (mutation *mutationResolver) RestoreTagShared(
	ctx context.Context, input model.RestoreTagSharedInput,
) (model.TagWriteResult, error) {
	commandID, target, invalid := parseTagSharedTarget(input.CommandID, input.Target)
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

func (mutation *mutationResolver) RetireTag(
	ctx context.Context, input model.RetireTagInput,
) (model.TagWriteResult, error) {
	commandID, target, invalid := parseTagSharedTarget(input.CommandID, input.Target)
	if invalid != "" {
		return &model.TagWriteInvalidInput{Field: invalid}, nil
	}

	command, err := content.NewTagRetire(commandID, target)

	return mutation.applyTagWrite(ctx, command, err)
}
