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

func (mutation *mutationResolver) SavePostSharedDraft(
	ctx context.Context, input model.SavePostSharedDraftInput,
) (model.SavePostSharedDraftResult, error) {
	if mutation.postSharedDraft == nil {
		return nil, internalFaultError{}
	}

	command, valid := parsePostSharedDraft(input)
	if !valid {
		return &model.PostDraftRejected{Code: model.PostDraftRejectionCodeInvalidInput, LinkIndex: nil}, nil
	}

	saved, err := mutation.postSharedDraft.Apply(ctx, currentAuthorization(ctx), command)
	if err == nil {
		return &model.PostSharedDraftSaved{
			PostID: saved.PostID.Bytes(), RevisionID: saved.Head.RevisionID.Bytes(),
			Version: strconv.FormatInt(saved.Head.Version, 10),
		}, nil
	}

	if errors.Is(err, application.ErrCommandConflict) {
		return &model.CommandConflict{Code: model.CommandConflictCodeCommandConflict}, nil
	}

	code := postDraftRejection(err)
	if code != "" {
		return &model.PostDraftRejected{Code: code, LinkIndex: nil}, nil
	}

	return nil, fmt.Errorf("save shared post draft: %w", err)
}

func parsePostSharedDraft(input model.SavePostSharedDraftInput) (content.PostSharedDraft, bool) {
	attachment, valid := optionalPostMediaID(input.AttachmentID)
	if !valid {
		return content.PostSharedDraft{}, false
	}

	command, _ := identifier.FromBytes(input.CommandID)
	post, _ := identifier.FromBytes(input.PostID)
	expected, _ := identifier.FromBytes(input.ExpectedRevisionID)
	request, err := content.NewPostSharedDraft(command, content.PostSharedDraftInput{
		PostID: post, ExpectedRevisionID: expected, AttachmentID: attachment,
		AuthorIDs: postInputIDs(input.AuthorIds), TagIDs: postInputIDs(input.TagIds),
	})

	return request, err == nil
}
