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

func (mutation *mutationResolver) PublishPost(
	ctx context.Context, input model.PublishPostInput,
) (model.PublishPostResult, error) {
	if mutation.postPublish == nil {
		return nil, internalFaultError{}
	}

	command, valid := parsePostPublish(input)
	if !valid {
		return &model.PostPublishRejected{Code: model.PostPublishRejectionCodeInvalidInput}, nil
	}

	receipt, err := mutation.postPublish.Apply(ctx, currentAuthorization(ctx), command)
	if err == nil {
		return wirePostPublished(receipt)
	}

	if errors.Is(err, application.ErrCommandConflict) {
		return &model.CommandConflict{Code: model.CommandConflictCodeCommandConflict}, nil
	}

	code := postPublishRejection(err)
	if code != "" {
		return &model.PostPublishRejected{Code: code}, nil
	}

	return nil, fmt.Errorf("publish post: %w", err)
}

func parsePostPublish(input model.PublishPostInput) (content.PostPublish, bool) {
	mode := content.PostPublishMode(0)

	switch input.Mode {
	case model.PostPublishModeLocaleOnly:
		mode = content.PublishLocaleOnly
	case model.PostPublishModeLocaleAndShared:
		mode = content.PublishLocaleAndShared
	}

	commandID, _ := identifier.FromBytes(input.CommandID)
	postID, _ := identifier.FromBytes(input.PostID)
	sharedID, _ := identifier.FromBytes(input.ExpectedSharedRevisionID)
	localeID, _ := identifier.FromBytes(input.ExpectedLocaleRevisionID)

	request, err := content.NewPostPublish(commandID, content.PostPublishTarget{
		PostID: postID, SharedRevisionID: sharedID, LocaleRevisionID: localeID,
		Locale: coreLocale(input.Locale), Mode: mode,
	})

	return request, err == nil
}

func wirePostPublished(receipt application.PostPublishReceipt) (*model.PostPublished, error) {
	code, err := wireLocale(receipt.Locale)
	if err != nil {
		return nil, err
	}

	return &model.PostPublished{
		PostID: receipt.PostID.Bytes(), Locale: code, SharedRevisionID: receipt.SharedRevisionID.Bytes(),
		LocaleRevisionID: receipt.LocaleRevisionID.Bytes(), FirstPublishedAt: receipt.FirstPublishedAt,
	}, nil
}

func postPublishRejection(err error) model.PostPublishRejectionCode {
	switch {
	case errors.Is(err, application.ErrUnauthenticated):
		return model.PostPublishRejectionCodeUnauthenticated
	case errors.Is(err, application.ErrForbidden):
		return model.PostPublishRejectionCodeForbidden
	case errors.Is(err, application.ErrPostDraftNotFound):
		return model.PostPublishRejectionCodeScopeUnavailable
	case errors.Is(err, application.ErrPostDraftStale):
		return model.PostPublishRejectionCodeStaleRevision
	case errors.Is(err, application.ErrPostPublishSharedRequired):
		return model.PostPublishRejectionCodeSharedRevisionRequired
	case errors.Is(err, application.ErrPostPublishExternalLinkUnavailable):
		return model.PostPublishRejectionCodeExternalLinkUnavailable
	default:
		return ""
	}
}
