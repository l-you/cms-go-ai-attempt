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

func (mutation *mutationResolver) RestoreExternalLink(
	ctx context.Context, input model.RestoreExternalLinkInput,
) (model.ExternalLinkRestoreResult, error) {
	if mutation.linkRestore == nil {
		return nil, internalFaultError{}
	}

	command, invalid := parseExternalLinkRestore(input)
	if invalid != "" {
		return &model.ExternalLinkRestoreInvalidInput{Field: invalid}, nil
	}

	receipt, err := mutation.linkRestore.Restore(ctx, currentAuthorization(ctx), command)
	if err == nil {
		return &model.ExternalLinkRestored{
			LinkID: receipt.LinkID.Bytes(), Locale: input.Target.Locale,
			Head: wireExternalLinkHead(receipt.State.Head), Retired: receipt.State.Retired,
		}, nil
	}

	if errors.Is(err, application.ErrCommandConflict) {
		return &model.CommandConflict{Code: model.CommandConflictCodeCommandConflict}, nil
	}

	if stale, found := errors.AsType[application.ExternalLinkRestoreStaleError](err); found {
		return &model.ExternalLinkRestoreStale{
			Current: wireExternalLinkHead(stale.Current.Head), Retired: stale.Current.Retired,
		}, nil
	}

	if code := externalLinkRestoreRejection(err); code != "" {
		return &model.ExternalLinkRestoreRejected{Code: code}, nil
	}

	return nil, fmt.Errorf("restore external link: %w", err)
}

func externalLinkRestoreRejection(err error) model.ExternalLinkRestoreRejectionCode {
	switch {
	case errors.Is(err, application.ErrUnauthenticated):
		return model.ExternalLinkRestoreRejectionCodeUnauthenticated
	case errors.Is(err, application.ErrForbidden):
		return model.ExternalLinkRestoreRejectionCodeForbidden
	case errors.Is(err, application.ErrExternalLinkRestoreNotFound):
		return model.ExternalLinkRestoreRejectionCodeScopeNotFound
	case errors.Is(err, application.ErrExternalLinkRestoreSource):
		return model.ExternalLinkRestoreRejectionCodeSourceNotFound
	case errors.Is(err, application.ErrExternalLinkRestoreRetired):
		return model.ExternalLinkRestoreRejectionCodeLinkRetired
	case errors.Is(err, application.ErrExternalLinkTargetTaken):
		return model.ExternalLinkRestoreRejectionCodeTargetURLTaken
	case errors.Is(err, application.ErrExternalLinkReferenced):
		return model.ExternalLinkRestoreRejectionCodeReferenced
	default:
		return ""
	}
}

func parseExternalLinkRestore(
	input model.RestoreExternalLinkInput,
) (content.ExternalLinkRestore, model.ExternalLinkRestoreInputField) {
	commandID, err := identifier.FromBytes(input.CommandID)
	if err != nil {
		return content.ExternalLinkRestore{}, model.ExternalLinkRestoreInputFieldCommandID
	}

	source, _ := identifier.FromBytes(input.SourceRevisionID)
	if !source.IsV7() {
		return content.ExternalLinkRestore{}, model.ExternalLinkRestoreInputFieldSourceRevisionID
	}

	target, invalid := parseExternalLinkRestoreTarget(input.Target)
	if invalid != "" {
		return content.ExternalLinkRestore{}, invalid
	}

	command, err := content.NewExternalLinkRestore(commandID, target, source)
	if err != nil {
		return content.ExternalLinkRestore{}, model.ExternalLinkRestoreInputFieldCommandID
	}

	return command, ""
}

func parseExternalLinkRestoreTarget(
	input *model.ExternalLinkRestoreTarget,
) (content.ExternalLinkRestoreTarget, model.ExternalLinkRestoreInputField) {
	var absent content.ExternalLinkRestoreTarget

	if input == nil {
		return absent, model.ExternalLinkRestoreInputFieldLinkID
	}

	linkID, _ := identifier.FromBytes(input.LinkID)
	if !linkID.IsV7() {
		return absent, model.ExternalLinkRestoreInputFieldLinkID
	}

	head, _ := identifier.FromBytes(input.ExpectedRevisionID)
	if !head.IsV7() {
		return absent, model.ExternalLinkRestoreInputFieldExpectedRevisionID
	}

	version, valid := parseAuthorExpectedVersion(input.ExpectedVersion)
	if !valid {
		return absent, model.ExternalLinkRestoreInputFieldExpectedVersion
	}

	target := content.ExternalLinkRestoreTarget{
		LinkID: linkID, Locale: "", ExpectedRevisionID: head, ExpectedVersion: version,
	}
	if input.Locale != nil {
		target.Locale = coreLocale(*input.Locale)
		if target.Locale == "" {
			return absent, model.ExternalLinkRestoreInputFieldLocale
		}
	}

	return target, ""
}
