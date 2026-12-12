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

func (mutation *mutationResolver) CreatePost(
	ctx context.Context, input model.CreatePostInput,
) (model.CreatePostResult, error) {
	if mutation.postCreation == nil {
		return nil, internalFaultError{}
	}

	command, valid := parsePostCreation(input)
	if !valid {
		return &model.PostCreationRejected{Code: model.PostDraftRejectionCodeInvalidInput, LinkIndex: nil}, nil
	}

	saved, err := mutation.postCreation.Create(ctx, currentAuthorization(ctx), command)
	if err == nil {
		code, err := wireLocale(saved.Locale)
		if err != nil {
			return nil, err
		}

		return &model.PostCreated{
			PostID: saved.PostID.Bytes(), Locale: code,
			GlobalRevisionID: saved.GlobalRevisionID.Bytes(), RevisionID: saved.RevisionID.Bytes(),
		}, nil
	}

	if errors.Is(err, application.ErrCommandConflict) {
		return &model.CommandConflict{Code: model.CommandConflictCodeCommandConflict}, nil
	}

	code := postDraftRejection(err)
	if code != "" {
		return &model.PostCreationRejected{Code: code, LinkIndex: postReferenceIndex(err)}, nil
	}

	return nil, fmt.Errorf("create post: %w", err)
}

func parsePostCreation(input model.CreatePostInput) (content.PostCreation, bool) {
	translation, err := content.NewPostTranslation(coreLocale(input.Locale), input.Title, input.Markdown)
	if err != nil {
		return content.PostCreation{}, false
	}

	attachment, valid := optionalPostMediaID(input.AttachmentID)
	if !valid {
		return content.PostCreation{}, false
	}

	media, valid := optionalPostMediaID(input.SeoMediaID)
	if !valid {
		return content.PostCreation{}, false
	}

	command, _ := identifier.FromBytes(input.CommandID)
	request, err := content.NewPostCreation(command, content.PostCreationInput{
		Translation: translation, Slug: input.Slug, AttachmentID: attachment, SEOMediaID: media,
		AuthorIDs: postInputIDs(input.AuthorIds), TagIDs: postInputIDs(input.TagIds),
		SEOTitle: optionalDraftText(input.SeoTitle), SEODescription: optionalDraftText(input.SeoDescription),
	})

	return request, err == nil
}

func postInputIDs[UUID ~[16]byte](values []UUID) []identifier.ID {
	ids := make([]identifier.ID, len(values))
	for index, value := range values {
		ids[index], _ = identifier.FromBytes(value)
	}

	return ids
}

func optionalPostMediaID[UUID ~[16]byte](value *UUID) (identifier.ID, bool) {
	if value == nil {
		return identifier.ID{}, true
	}

	id, err := identifier.FromBytes(*value)

	return id, err == nil && id.IsV7()
}

func postReferenceIndex(err error) *int {
	invalid, ok := errors.AsType[content.MarkdownReferenceError](err)
	if !ok {
		return nil
	}

	return &invalid.LinkIndex
}
