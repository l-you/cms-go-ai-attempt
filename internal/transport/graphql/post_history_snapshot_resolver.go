package graphql

import (
	"context"
	"fmt"
	"strconv"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/transport/graphql/model"
)

func (query *queryResolver) AdminPostRevision(
	ctx context.Context, selector model.PostHistoryRevisionSelector,
) (*model.AdminPostRevision, error) {
	if query.postHistory == nil {
		return nil, internalFaultError{}
	}

	revisionID, _ := identifier.FromBytes(selector.RevisionID)

	snapshot, found, err := query.postHistory.Snapshot(
		ctx, currentAuthorization(ctx), corePostHistoryScope(*selector.Scope), revisionID,
	)
	if err != nil {
		return nil, fmt.Errorf("read editorial post revision: %w", err)
	}

	if !found {
		var absent *model.AdminPostRevision

		return absent, nil
	}

	return wirePostHistorySnapshot(snapshot, selector.Scope.Locale)
}

func wirePostHistorySnapshot(
	snapshot application.PostHistorySnapshot, code *model.Locale,
) (*model.AdminPostRevision, error) {
	result := &model.AdminPostRevision{
		RevisionID: snapshot.Head.RevisionID.Bytes(), Sequence: strconv.FormatInt(snapshot.Head.Version, 10),
		Shared: nil, Localized: nil,
	}

	if shared := snapshot.Shared; shared != nil && code == nil {
		wire := &model.PostSharedHistorySnapshot{AuthorIds: nil, TagIds: nil, AttachmentID: nil}
		assignEditorIDs(&wire.AuthorIds, shared.AuthorIDs)
		assignEditorIDs(&wire.TagIds, shared.TagIDs)
		assignEditorID(&wire.AttachmentID, shared.Attachment)
		result.Shared = wire

		return result, nil
	}

	if localized := snapshot.Localized; localized != nil && code != nil {
		wire := &model.PostLocalizedHistorySnapshot{
			Locale: *code, Title: localized.Title, Markdown: localized.Markdown, Slug: localized.Slug,
			SeoTitle: localized.SEOTitle, SeoDescription: localized.SEODescription,
			SeoMediaID: nil, SourceRevisionID: nil,
		}
		assignEditorID(&wire.SeoMediaID, localized.SEOMedia)
		assignEditorID(&wire.SourceRevisionID, localized.SourceRevisionID)
		result.Localized = wire

		return result, nil
	}

	return nil, internalFaultError{}
}
