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

func (mutation *mutationResolver) UnpublishPost(
	ctx context.Context, input model.UnpublishPostInput,
) (model.UnpublishPostResult, error) {
	if mutation.postUnpublish == nil {
		return nil, internalFaultError{}
	}

	command, valid := parsePostUnpublish(input)
	if !valid {
		return &model.PostUnpublishRejected{Code: model.PostUnpublishRejectionCodeInvalidInput}, nil
	}

	receipt, err := mutation.postUnpublish.Apply(ctx, currentAuthorization(ctx), command)
	if err == nil {
		return wirePostUnpublished(receipt)
	}

	if errors.Is(err, application.ErrCommandConflict) {
		return &model.CommandConflict{Code: model.CommandConflictCodeCommandConflict}, nil
	}

	code := postUnpublishRejection(err)
	if code != "" {
		return &model.PostUnpublishRejected{Code: code}, nil
	}

	return nil, fmt.Errorf("unpublish post: %w", err)
}

func parsePostUnpublish(input model.UnpublishPostInput) (content.PostUnpublish, bool) {
	commandID, _ := identifier.FromBytes(input.CommandID)
	postID, _ := identifier.FromBytes(input.PostID)
	sharedID, _ := identifier.FromBytes(input.ExpectedSharedRevisionID)
	localeID, _ := identifier.FromBytes(input.ExpectedLocaleRevisionID)

	request, err := content.NewPostUnpublish(commandID, content.PostUnpublishTarget{
		PostID: postID, SharedRevisionID: sharedID, LocaleRevisionID: localeID,
		Locale: coreLocale(input.Locale),
	})

	return request, err == nil
}

func wirePostUnpublished(receipt application.PostUnpublishReceipt) (*model.PostUnpublished, error) {
	code, err := wireLocale(receipt.Locale)
	if err != nil {
		return nil, err
	}

	return &model.PostUnpublished{
		PostID: receipt.PostID.Bytes(), Locale: code, SharedRevisionID: receipt.SharedRevisionID.Bytes(),
		LocaleRevisionID: receipt.LocaleRevisionID.Bytes(), FirstPublishedAt: receipt.FirstPublishedAt,
	}, nil
}

func postUnpublishRejection(err error) model.PostUnpublishRejectionCode {
	switch {
	case errors.Is(err, application.ErrUnauthenticated):
		return model.PostUnpublishRejectionCodeUnauthenticated
	case errors.Is(err, application.ErrForbidden):
		return model.PostUnpublishRejectionCodeForbidden
	case errors.Is(err, application.ErrPostDraftNotFound):
		return model.PostUnpublishRejectionCodeScopeUnavailable
	case errors.Is(err, application.ErrPostDraftStale):
		return model.PostUnpublishRejectionCodeStaleRevision
	default:
		return ""
	}
}
