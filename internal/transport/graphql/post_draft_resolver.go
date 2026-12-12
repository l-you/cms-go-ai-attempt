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

func (mutation *mutationResolver) SavePostTranslationDraft(
	ctx context.Context, input model.SavePostTranslationDraftInput,
) (model.SavePostTranslationDraftResult, error) {
	if mutation.postDraft == nil {
		return nil, internalFaultError{}
	}

	command, valid := parsePostDraft(input)
	if !valid {
		return &model.PostDraftRejected{Code: model.PostDraftRejectionCodeInvalidInput, LinkIndex: nil}, nil
	}

	saved, err := mutation.postDraft.Apply(ctx, currentAuthorization(ctx), command)
	if err == nil {
		code, err := wireLocale(saved.Locale)
		if err != nil {
			return nil, err
		}

		return &model.PostDraftSaved{
			PostID: saved.PostID.Bytes(), Locale: code, RevisionID: saved.Head.RevisionID.Bytes(),
			Version: strconv.FormatInt(saved.Head.Version, 10),
		}, nil
	}

	if errors.Is(err, application.ErrCommandConflict) {
		return &model.CommandConflict{Code: model.CommandConflictCodeCommandConflict}, nil
	}

	code := postDraftRejection(err)
	if code != "" {
		return &model.PostDraftRejected{Code: code, LinkIndex: postReferenceIndex(err)}, nil
	}

	return nil, fmt.Errorf("save localized post draft: %w", err)
}

func postDraftRejection(err error) model.PostDraftRejectionCode {
	switch {
	case errors.Is(err, content.ErrMarkdownReference):
		return model.PostDraftRejectionCodeInvalidMarkdownReference
	case errors.Is(err, application.ErrUnauthenticated):
		return model.PostDraftRejectionCodeUnauthenticated
	case errors.Is(err, application.ErrForbidden):
		return model.PostDraftRejectionCodeForbidden
	case errors.Is(err, application.ErrPostDraftStale):
		return model.PostDraftRejectionCodeStaleRevision
	case errors.Is(err, application.ErrPostDraftNotFound):
		return model.PostDraftRejectionCodeScopeUnavailable
	case errors.Is(err, application.ErrPostDraftSlugTaken):
		return model.PostDraftRejectionCodeSlugTaken
	default:
		return ""
	}
}

func parsePostDraft(input model.SavePostTranslationDraftInput) (content.PostDraftCommand, bool) {
	translation, err := content.NewPostTranslation(coreLocale(input.Locale), input.Title, input.Markdown)
	if err != nil {
		return content.PostDraftCommand{}, false
	}

	command, _ := identifier.FromBytes(input.CommandID)
	post, _ := identifier.FromBytes(input.PostID)
	expected, _ := identifier.FromBytes(input.ExpectedRevisionID)

	payload := content.PostDraftInput{
		PostID: post, ExpectedRevisionID: expected, Translation: translation, Slug: input.Slug,
		SEOTitle: optionalDraftText(input.SeoTitle), SEODescription: optionalDraftText(input.SeoDescription),
		SEOMediaID: identifier.ID{}, SaveKind: postDraftSaveKind(input.SaveKind),
	}
	if input.SeoMediaID != nil {
		payload.SEOMediaID, err = identifier.FromBytes(*input.SeoMediaID)
		if err != nil || !payload.SEOMediaID.IsV7() {
			return content.PostDraftCommand{}, false
		}
	}

	request, err := content.NewPostDraftCommand(command, payload)

	return request, err == nil
}

func postDraftSaveKind(value model.PostDraftSaveKind) content.PostDraftSaveKind {
	switch value {
	case model.PostDraftSaveKindAutosave:
		return content.PostDraftAutosave
	case model.PostDraftSaveKindManual:
		return content.PostDraftManual
	default:
		return 0
	}
}

func optionalDraftText(value *string) string {
	if value == nil {
		return ""
	}

	return *value
}
