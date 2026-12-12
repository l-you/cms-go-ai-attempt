package graphql

import (
	"context"
	"errors"
	"fmt"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/media"
	"github.com/RevoTale/cms-go/internal/transport/graphql/model"
)

func (mutation *mutationResolver) AddMediaLocale(
	ctx context.Context, input model.AddMediaLocaleInput,
) (model.MediaTranslationResult, error) {
	var command media.TranslationCommand

	if input.Scope == nil || input.Text == nil {
		return mutation.applyMediaTranslation(ctx, command)
	}

	text, err := media.NewLocalizedText(input.Text.Alt, input.Text.Description, input.Text.Caption)
	if err == nil {
		scope := coreMediaTextScope(*input.Scope)
		commandID, _ := identifier.FromBytes(input.CommandID)
		command, _ = media.NewAddTranslation(commandID, scope.MediaID, scope.Locale, text)
	}

	return mutation.applyMediaTranslation(ctx, command)
}

func (mutation *mutationResolver) EditMediaTranslation(
	ctx context.Context, input model.EditMediaTranslationInput,
) (model.MediaTranslationResult, error) {
	scope, head := coreMediaTranslationTarget(input.Target)

	var command media.TranslationCommand

	if input.Text == nil {
		return mutation.applyMediaTranslation(ctx, command)
	}

	text, err := media.NewLocalizedText(input.Text.Alt, input.Text.Description, input.Text.Caption)
	if err == nil {
		commandID, _ := identifier.FromBytes(input.CommandID)
		command, _ = media.NewEditTranslation(commandID, scope.MediaID, scope.Locale, head.Version, head.RevisionID, text)
	}

	return mutation.applyMediaTranslation(ctx, command)
}

func (mutation *mutationResolver) RestoreMediaTranslation(
	ctx context.Context, input model.RestoreMediaTranslationInput,
) (model.MediaTranslationResult, error) {
	scope, head := coreMediaTranslationTarget(input.Target)
	commandID, _ := identifier.FromBytes(input.CommandID)
	sourceID, _ := identifier.FromBytes(input.SourceRevisionID)
	command, _ := media.NewRestoreTranslation(
		commandID, scope.MediaID, scope.Locale, head.Version, head.RevisionID, sourceID,
	)

	return mutation.applyMediaTranslation(ctx, command)
}

func coreMediaTranslationTarget(
	input *model.MediaTranslationTarget,
) (application.MediaTextScope, application.MetadataHead) {
	var absentScope application.MediaTextScope

	var absentHead application.MetadataHead

	if input == nil || input.Scope == nil {
		return absentScope, absentHead
	}

	version, valid := parseAuthorExpectedVersion(input.ExpectedVersion)
	if !valid {
		return absentScope, absentHead
	}

	revisionID, _ := identifier.FromBytes(input.ExpectedRevisionID)

	return coreMediaTextScope(*input.Scope), application.MetadataHead{RevisionID: revisionID, Version: version}
}

func (mutation *mutationResolver) applyMediaTranslation(
	ctx context.Context, command media.TranslationCommand,
) (model.MediaTranslationResult, error) {
	if mutation.mediaTranslation == nil {
		return nil, internalFaultError{}
	}

	receipt, err := mutation.mediaTranslation.Apply(ctx, currentAuthorization(ctx), command)

	switch {
	case err == nil:
		return wireMediaTranslationReceipt(receipt)
	case errors.Is(err, media.ErrInvalidTranslationCommand):
		return &model.MediaTranslationInvalid{Code: model.MediaTranslationInvalidCodeInvalidInput}, nil
	case errors.Is(err, application.ErrCommandConflict):
		return &model.CommandConflict{Code: model.CommandConflictCodeCommandConflict}, nil
	}

	if code := mediaTranslationRejection(err); code != "" {
		return &model.MediaTranslationRejected{Code: code}, nil
	}

	return nil, fmt.Errorf("apply media translation: %w", err)
}

func wireMediaTranslationReceipt(receipt application.MediaTranslationReceipt) (*model.MediaTranslationAccepted, error) {
	code, err := wireLocale(receipt.Scope.Locale)
	if err != nil {
		return nil, err
	}

	return &model.MediaTranslationAccepted{
		MediaID: receipt.Scope.MediaID.Bytes(), Locale: code,
		Head: wireMediaTextHead(receipt.Head), Unchanged: receipt.Unchanged,
	}, nil
}

func mediaTranslationRejection(err error) model.MediaTranslationRejectionCode {
	switch {
	case errors.Is(err, application.ErrUnauthenticated):
		return model.MediaTranslationRejectionCodeUnauthenticated
	case errors.Is(err, application.ErrForbidden):
		return model.MediaTranslationRejectionCodeForbidden
	case errors.Is(err, application.ErrMediaTranslationNotFound):
		return model.MediaTranslationRejectionCodeMediaNotFound
	case errors.Is(err, application.ErrMediaTranslationLocale):
		return model.MediaTranslationRejectionCodeLocaleUnavailable
	case errors.Is(err, application.ErrMediaTranslationStale):
		return model.MediaTranslationRejectionCodeStaleRevision
	case errors.Is(err, application.ErrMediaTranslationSource):
		return model.MediaTranslationRejectionCodeSourceNotFound
	default:
		return ""
	}
}
