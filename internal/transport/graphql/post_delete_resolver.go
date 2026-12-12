package graphql

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/transport/graphql/model"
)

func (mutation *mutationResolver) DeletePost(
	ctx context.Context, input model.DeletePostInput,
) (model.DeletePostResult, error) {
	if mutation.postDelete == nil {
		return nil, internalFaultError{}
	}

	command, valid := parseDeletePost(input)
	if !valid {
		return &model.PostDeleteRejected{Code: model.PostDeleteRejectionCodeInvalidInput}, nil
	}

	receipt, err := mutation.postDelete.Apply(ctx, currentAuthorization(ctx), command)
	if err == nil {
		return &model.PostDeleted{PostID: receipt.PostID.Bytes(), DeletedAt: receipt.DeletedAt}, nil
	}

	if errors.Is(err, application.ErrCommandConflict) {
		return &model.CommandConflict{Code: model.CommandConflictCodeCommandConflict}, nil
	}

	code := postDeleteRejection(err)
	if code != "" {
		return &model.PostDeleteRejected{Code: code}, nil
	}

	return nil, fmt.Errorf("delete post: %w", err)
}

func parseDeletePost(input model.DeletePostInput) (content.PostDelete, bool) {
	var expected content.PostDeletionToken

	encoding := base64.RawURLEncoding.Strict()
	if len(input.ExpectedState) != encoding.EncodedLen(len(expected)) {
		return content.PostDelete{}, false
	}

	length, err := encoding.Decode(expected[:], []byte(input.ExpectedState))
	if err != nil || length != len(expected) {
		return content.PostDelete{}, false
	}

	commandID, _ := identifier.FromBytes(input.CommandID)
	postID, _ := identifier.FromBytes(input.PostID)

	command, err := content.NewPostDelete(commandID, postID, expected)

	return command, err == nil
}

func postDeleteRejection(err error) model.PostDeleteRejectionCode {
	switch {
	case errors.Is(err, application.ErrUnauthenticated):
		return model.PostDeleteRejectionCodeUnauthenticated
	case errors.Is(err, application.ErrForbidden):
		return model.PostDeleteRejectionCodeForbidden
	case errors.Is(err, application.ErrPostDraftNotFound):
		return model.PostDeleteRejectionCodeScopeUnavailable
	case errors.Is(err, application.ErrPostDraftStale):
		return model.PostDeleteRejectionCodeStaleRevision
	case errors.Is(err, application.ErrPostDeleteReferenced):
		return model.PostDeleteRejectionCodeReferenced
	default:
		return ""
	}
}

func (query *queryResolver) AdminPostDeletion(
	ctx context.Context, selector model.AdminPostDeletionSelector,
) (*model.AdminPostDeletion, error) {
	if query.postEditor == nil {
		return nil, internalFaultError{}
	}

	postID, _ := identifier.FromBytes(selector.PostID)

	token, found, err := query.postEditor.DeletionToken(ctx, currentAuthorization(ctx), postID)
	if err != nil {
		return nil, fmt.Errorf("read deletion snapshot: %w", err)
	}

	if !found {
		var absent *model.AdminPostDeletion

		return absent, nil
	}

	return &model.AdminPostDeletion{
		PostID: selector.PostID, StateToken: base64.RawURLEncoding.EncodeToString(token[:]),
	}, nil
}
