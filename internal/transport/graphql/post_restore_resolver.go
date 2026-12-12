package graphql

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/transport/graphql/model"
)

func (mutation *mutationResolver) RestorePost(
	ctx context.Context, input model.RestorePostInput,
) (model.RestorePostResult, error) {
	if mutation.postRestore == nil {
		return nil, internalFaultError{}
	}

	command, valid := parsePostRestore(input)
	if !valid {
		return &model.PostRestoreRejected{Code: model.PostRestoreRejectionCodeInvalidInput}, nil
	}

	receipt, err := mutation.postRestore.Apply(ctx, currentAuthorization(ctx), command)
	if err == nil {
		return wirePostRestored(receipt)
	}

	if errors.Is(err, application.ErrCommandConflict) {
		return &model.CommandConflict{Code: model.CommandConflictCodeCommandConflict}, nil
	}

	code := postRestoreRejection(err)
	if code != "" {
		return &model.PostRestoreRejected{Code: code}, nil
	}

	return nil, fmt.Errorf("restore post: %w", err)
}

func parsePostRestore(input model.RestorePostInput) (content.PostRestore, bool) {
	commandID, _ := identifier.FromBytes(input.CommandID)
	postID, _ := identifier.FromBytes(input.PostID)
	expected, _ := identifier.FromBytes(input.ExpectedRevisionID)
	source, _ := identifier.FromBytes(input.SourceRevisionID)
	target := content.PostRestoreTarget{
		PostID: postID, ExpectedRevisionID: expected, SourceRevisionID: source, Locale: "",
	}

	if input.Locale != nil {
		target.Locale = coreLocale(*input.Locale)
		if target.Locale == "" {
			return content.PostRestore{}, false
		}
	}

	command, err := content.NewPostRestore(commandID, target)

	return command, err == nil
}

func wirePostRestored(receipt application.PostRestoreReceipt) (*model.PostRestored, error) {
	result := &model.PostRestored{
		PostID: receipt.PostID.Bytes(), Locale: nil, SourceRevisionID: receipt.SourceRevisionID.Bytes(),
		RevisionID: receipt.Head.RevisionID.Bytes(), Version: strconv.FormatInt(receipt.Head.Version, 10),
	}

	if receipt.Locale != "" {
		code, err := wireLocale(receipt.Locale)
		if err != nil {
			return nil, err
		}

		result.Locale = &code
	}

	return result, nil
}

func postRestoreRejection(err error) model.PostRestoreRejectionCode {
	switch {
	case errors.Is(err, application.ErrUnauthenticated):
		return model.PostRestoreRejectionCodeUnauthenticated
	case errors.Is(err, application.ErrForbidden):
		return model.PostRestoreRejectionCodeForbidden
	case errors.Is(err, application.ErrPostDraftNotFound):
		return model.PostRestoreRejectionCodeScopeUnavailable
	case errors.Is(err, application.ErrPostDraftStale):
		return model.PostRestoreRejectionCodeStaleRevision
	case errors.Is(err, application.ErrPostRestoreSourceUnavailable):
		return model.PostRestoreRejectionCodeSourceUnavailable
	case errors.Is(err, application.ErrPostDraftSlugTaken):
		return model.PostRestoreRejectionCodeSlugTaken
	default:
		return ""
	}
}
