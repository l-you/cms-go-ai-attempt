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

func (mutation *mutationResolver) UnpublishAllPostLocales(
	ctx context.Context, input model.UnpublishAllPostLocalesInput,
) (model.UnpublishAllPostLocalesResult, error) {
	if mutation.postWideUnpublish == nil {
		return nil, internalFaultError{}
	}

	command, valid := parsePostWideUnpublish(input)
	if !valid {
		return &model.PostUnpublishRejected{Code: model.PostUnpublishRejectionCodeInvalidInput}, nil
	}

	receipt, err := mutation.postWideUnpublish.Apply(ctx, currentAuthorization(ctx), command)
	if err == nil {
		return wirePostWideUnpublished(receipt)
	}

	if errors.Is(err, application.ErrCommandConflict) {
		return &model.CommandConflict{Code: model.CommandConflictCodeCommandConflict}, nil
	}

	code := postUnpublishRejection(err)
	if code != "" {
		return &model.PostUnpublishRejected{Code: code}, nil
	}

	return nil, fmt.Errorf("unpublish all post locales: %w", err)
}

func parsePostWideUnpublish(input model.UnpublishAllPostLocalesInput) (content.PostWideUnpublish, bool) {
	if len(input.ExpectedLocales) > content.MaxPostPublicationLocales {
		return content.PostWideUnpublish{}, false
	}

	observed := make([]content.PublishedLocaleHead, 0, len(input.ExpectedLocales))

	for _, value := range input.ExpectedLocales {
		revisionID, _ := identifier.FromBytes(value.LocaleRevisionID)
		observed = append(observed, content.PublishedLocaleHead{
			Locale: coreLocale(value.Locale), RevisionID: revisionID,
		})
	}

	commandID, _ := identifier.FromBytes(input.CommandID)
	postID, _ := identifier.FromBytes(input.PostID)
	sharedID, _ := identifier.FromBytes(input.ExpectedSharedRevisionID)

	command, err := content.NewPostWideUnpublish(commandID, postID, sharedID, observed)

	return command, err == nil
}

func wirePostWideUnpublished(receipt application.PostWideUnpublishReceipt) (*model.PostWideUnpublished, error) {
	locales := make([]model.WithdrawnPostLocale, 0, len(receipt.Locales))

	for _, head := range receipt.Locales {
		code, err := wireLocale(head.Locale)
		if err != nil {
			return nil, err
		}

		locales = append(locales, model.WithdrawnPostLocale{Locale: code, LocaleRevisionID: head.RevisionID.Bytes()})
	}

	return &model.PostWideUnpublished{
		PostID: receipt.PostID.Bytes(), SharedRevisionID: receipt.SharedRevisionID.Bytes(),
		FirstPublishedAt: receipt.FirstPublishedAt, Locales: locales,
	}, nil
}
