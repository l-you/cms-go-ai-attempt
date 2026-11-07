package graphql

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/transport/graphql/model"
)

func (mutation *mutationResolver) applyTagWrite(
	ctx context.Context, command content.TagWriteCommand, constructErr error,
) (model.TagWriteResult, error) {
	if constructErr != nil {
		return nil, fmt.Errorf("construct tag write: %w", constructErr)
	}

	if mutation.tagWrites == nil {
		return nil, internalFaultError{}
	}

	receipt, err := mutation.tagWrites.Apply(ctx, currentAuthorization(ctx), command)
	if err == nil {
		return wireTagWriteReceipt(receipt)
	}

	if stale, ok := errors.AsType[application.TagWriteStaleError](err); ok {
		return &model.TagWriteStale{Current: wireTagHead(stale.Current.Head), Retired: stale.Current.Retired}, nil
	}

	if errors.Is(err, application.ErrCommandConflict) {
		return &model.CommandConflict{Code: model.CommandConflictCodeCommandConflict}, nil
	}

	if code := tagWriteRejection(err); code != "" {
		return &model.TagWriteRejected{Code: code}, nil
	}

	return nil, fmt.Errorf("write tag: %w", err)
}

func wireTagWriteReceipt(receipt application.TagWriteReceipt) (*model.TagWriteAccepted, error) {
	var code *model.Locale

	if receipt.Locale != "" {
		value, err := wireLocale(receipt.Locale)
		if err != nil {
			return nil, err
		}

		code = &value
	}

	return &model.TagWriteAccepted{
		TagID: receipt.TagID.Bytes(), Locale: code, Head: wireTagHead(receipt.State.Head), Retired: receipt.State.Retired,
	}, nil
}

func wireTagHead(head application.MetadataHead) *model.TagHead {
	return &model.TagHead{RevisionID: head.RevisionID.Bytes(), Version: strconv.FormatInt(head.Version, 10)}
}

func tagWriteRejection(err error) model.TagWriteRejectionCode {
	switch {
	case errors.Is(err, application.ErrUnauthenticated):
		return model.TagWriteRejectionCodeUnauthenticated
	case errors.Is(err, application.ErrForbidden):
		return model.TagWriteRejectionCodeForbidden
	case errors.Is(err, application.ErrTagWriteNotFound):
		return model.TagWriteRejectionCodeScopeNotFound
	case errors.Is(err, application.ErrTagRestoreSource):
		return model.TagWriteRejectionCodeSourceNotFound
	case errors.Is(err, application.ErrTagRetired):
		return model.TagWriteRejectionCodeTagRetired
	case errors.Is(err, application.ErrTagIdentifierTaken):
		return model.TagWriteRejectionCodeIdentifierTaken
	default:
		return ""
	}
}
