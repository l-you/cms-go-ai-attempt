package graphql

import (
	"context"
	"fmt"
	"strconv"

	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/transport/graphql/model"
)

func (query *queryResolver) AdminPostDraft(
	ctx context.Context, selector model.AdminPostDraftSelector,
) (*model.AdminPostDraft, error) {
	if query.postEditor == nil {
		return nil, internalFaultError{}
	}

	postID, _ := identifier.FromBytes(selector.PostID)

	draft, found, err := query.postEditor.Draft(ctx, currentAuthorization(ctx), postID, coreLocale(selector.Locale))
	if err != nil {
		return nil, fmt.Errorf("read editorial post draft: %w", err)
	}

	if !found {
		var absent *model.AdminPostDraft

		return absent, nil
	}

	result := &model.AdminPostDraft{
		PostID: selector.PostID, Locale: selector.Locale,
		AuthorIds: nil, TagIds: nil, AttachmentID: nil,
		SharedDraftRevisionID:     draft.SharedDraft.RevisionID.Bytes(),
		SharedDraftVersion:        strconv.FormatInt(draft.SharedDraft.Version, 10),
		SharedPublishedRevisionID: nil,
		DraftRevisionID:           draft.Draft.RevisionID.Bytes(), DraftVersion: strconv.FormatInt(draft.Draft.Version, 10),
		PublishedRevisionID: nil,
		Title:               draft.Title, Markdown: draft.Markdown, Slug: draft.Slug,
		SeoTitle: draft.SEOTitle, SeoDescription: draft.SEODescription, SeoMediaID: nil,
	}
	assignEditorIDs(&result.AuthorIds, draft.AuthorIDs)
	assignEditorIDs(&result.TagIds, draft.TagIDs)
	assignEditorID(&result.AttachmentID, draft.Attachment)
	assignEditorID(&result.SharedPublishedRevisionID, draft.SharedPublished)
	assignEditorID(&result.PublishedRevisionID, draft.Published)
	assignEditorID(&result.SeoMediaID, draft.SEOMedia)

	return result, nil
}

func assignEditorID[UUID ~[16]byte](destination **UUID, id identifier.ID) {
	if id.Valid() {
		value := UUID(id.Bytes())
		*destination = &value
	}
}

func assignEditorIDs[UUID ~[16]byte](destination *[]UUID, ids []identifier.ID) {
	result := make([]UUID, len(ids))
	for index, id := range ids {
		result[index] = id.Bytes()
	}

	*destination = result
}
