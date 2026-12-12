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

func (mutation *mutationResolver) EditAuthorShared(
	ctx context.Context, input model.EditAuthorSharedInput,
) (model.AuthorSharedResult, error) {
	commandID, target, invalid := parseAuthorSharedTarget(input.CommandID, input.Target)
	if invalid != "" {
		return &model.AuthorSharedInvalidInput{Field: invalid}, nil
	}

	profile, invalidProfile := parseAuthorProfile(input.Slug, input.UserID, (*[16]byte)(input.AvatarID))
	if invalidProfile != "" {
		return &model.AuthorSharedInvalidInput{Field: model.AuthorSharedInputField(invalidProfile)}, nil
	}

	command, err := content.NewAuthorSharedEdit(commandID, target, profile)

	return mutation.applyAuthorShared(ctx, command, err)
}

func (mutation *mutationResolver) RestoreAuthorShared(
	ctx context.Context, input model.RestoreAuthorSharedInput,
) (model.AuthorSharedResult, error) {
	commandID, target, invalid := parseAuthorSharedTarget(input.CommandID, input.Target)
	if invalid != "" {
		return &model.AuthorSharedInvalidInput{Field: invalid}, nil
	}

	source, valid := parseAuthorRevisionID(input.SourceRevisionID)
	if !valid {
		return &model.AuthorSharedInvalidInput{Field: model.AuthorSharedInputFieldSourceRevisionID}, nil
	}

	command, err := content.NewAuthorSharedRestore(commandID, target, source)

	return mutation.applyAuthorShared(ctx, command, err)
}

func (mutation *mutationResolver) RetireAuthor(
	ctx context.Context, input model.RetireAuthorInput,
) (model.AuthorSharedResult, error) {
	commandID, target, invalid := parseAuthorSharedTarget(input.CommandID, input.Target)
	if invalid != "" {
		return &model.AuthorSharedInvalidInput{Field: invalid}, nil
	}

	command, err := content.NewAuthorSharedRetire(commandID, target)

	return mutation.applyAuthorShared(ctx, command, err)
}

func parseAuthorRevisionID(raw [16]byte) (identifier.ID, bool) {
	id, err := identifier.FromBytes(raw)

	return id, err == nil && id.IsV7()
}

func parseAuthorSharedTarget(command [16]byte, input *model.AuthorSharedTarget) (
	identifier.ID, content.AuthorSharedTarget, model.AuthorSharedInputField,
) {
	var absent content.AuthorSharedTarget

	commandID, err := identifier.FromBytes(command)
	if err != nil {
		return identifier.ID{}, absent, model.AuthorSharedInputFieldCommandID
	}

	if input == nil {
		return commandID, absent, model.AuthorSharedInputFieldAuthorID
	}

	authorID, err := identifier.FromBytes(input.AuthorID)
	if err != nil || !authorID.IsV7() {
		return commandID, absent, model.AuthorSharedInputFieldAuthorID
	}

	revisionID, valid := parseAuthorRevisionID(input.ExpectedRevisionID)
	if !valid {
		return commandID, absent, model.AuthorSharedInputFieldExpectedRevisionID
	}

	version, valid := parseAuthorExpectedVersion(input.ExpectedVersion)
	if !valid {
		return commandID, absent, model.AuthorSharedInputFieldExpectedVersion
	}

	return commandID, content.AuthorSharedTarget{
		AuthorID: authorID, ExpectedRevisionID: revisionID, ExpectedVersion: version,
	}, ""
}

func (mutation *mutationResolver) applyAuthorShared(
	ctx context.Context, command content.AuthorSharedCommand, constructErr error,
) (model.AuthorSharedResult, error) {
	if constructErr != nil {
		return nil, fmt.Errorf("construct shared author command: %w", constructErr)
	}

	if mutation.authorShared == nil {
		return nil, internalFaultError{}
	}

	receipt, err := mutation.authorShared.Apply(ctx, currentAuthorization(ctx), command)
	if err == nil {
		return &model.AuthorSharedAccepted{
			AuthorID: receipt.AuthorID.Bytes(), Head: wireAuthorHead(receipt.State.Head), Retired: receipt.State.Retired,
		}, nil
	}

	if stale, ok := errors.AsType[application.AuthorSharedStaleError](err); ok {
		return &model.AuthorSharedStale{Current: wireAuthorHead(stale.Current.Head), Retired: stale.Current.Retired}, nil
	}

	if errors.Is(err, application.ErrCommandConflict) {
		return &model.CommandConflict{Code: model.CommandConflictCodeCommandConflict}, nil
	}

	if code := sharedAuthorRejection(err); code != "" {
		return &model.AuthorSharedRejected{Code: code}, nil
	}

	return nil, fmt.Errorf("write shared author: %w", err)
}

func sharedAuthorRejection(err error) model.AuthorSharedRejectionCode {
	switch {
	case errors.Is(err, application.ErrUnauthenticated):
		return model.AuthorSharedRejectionCodeUnauthenticated
	case errors.Is(err, application.ErrForbidden):
		return model.AuthorSharedRejectionCodeForbidden
	case errors.Is(err, application.ErrAuthorSharedNotFound):
		return model.AuthorSharedRejectionCodeAuthorNotFound
	case errors.Is(err, application.ErrAuthorSharedSource):
		return model.AuthorSharedRejectionCodeSourceNotFound
	case errors.Is(err, application.ErrAuthorSharedReferenced):
		return model.AuthorSharedRejectionCodeReferenced
	case errors.Is(err, application.ErrAuthorSharedRetired):
		return model.AuthorSharedRejectionCodeAuthorRetired
	case errors.Is(err, application.ErrAuthorSlugTaken):
		return model.AuthorSharedRejectionCodeSlugTaken
	case errors.Is(err, application.ErrAuthorReferenceUnavailable):
		return model.AuthorSharedRejectionCodeReferenceUnavailable
	default:
		return ""
	}
}
