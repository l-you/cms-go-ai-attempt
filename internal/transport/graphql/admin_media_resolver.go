package graphql

import (
	"context"
	"fmt"
	"strconv"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/media"
	"github.com/RevoTale/cms-go/internal/transport/graphql/model"
)

func (query *queryResolver) AdminMediaText(
	ctx context.Context, scope model.MediaTextScope,
) (*model.AdminMediaText, error) {
	if query.adminMedia == nil {
		return nil, internalFaultError{}
	}

	text, found, err := query.adminMedia.Current(ctx, currentAuthorization(ctx), coreMediaTextScope(scope))
	if err != nil {
		return nil, fmt.Errorf("read admin media text: %w", err)
	}

	if !found {
		var absent *model.AdminMediaText

		return absent, nil
	}

	description, caption := wireOptionalMediaText(text.Text)

	return &model.AdminMediaText{Head: wireMediaTextHead(text.Head), Alt: text.Text.Alt(),
		Description: description, Caption: caption}, nil
}

func (query *queryResolver) AdminMediaHistory(
	ctx context.Context, scope model.MediaTextScope, first int, after *string,
) (*model.MediaTextHistoryPage, error) {
	if query.adminMedia == nil {
		return nil, internalFaultError{}
	}

	page, err := query.adminMedia.History(ctx, currentAuthorization(ctx), coreMediaTextScope(scope), first, after)
	if err != nil {
		return nil, fmt.Errorf("read admin media history: %w", err)
	}

	result := &model.MediaTextHistoryPage{
		Entries:   make([]model.MediaTextHistoryEntry, 0, len(page.Entries)),
		EndCursor: page.EndCursor, HasNextPage: page.HasNextPage,
	}

	for _, entry := range page.Entries {
		wireEntry, err := wireMediaTextEntry(entry)
		if err != nil {
			return nil, err
		}

		result.Entries = append(result.Entries, wireEntry)
	}

	return result, nil
}

func (query *queryResolver) AdminMediaRevision(
	ctx context.Context, selector model.MediaRevisionSelector,
) (*model.AdminMediaRevision, error) {
	if query.adminMedia == nil || selector.Scope == nil {
		return nil, internalFaultError{}
	}

	revisionID, _ := identifier.FromBytes(selector.RevisionID)

	revision, found, err := query.adminMedia.Revision(
		ctx, currentAuthorization(ctx), coreMediaTextScope(*selector.Scope), revisionID,
	)
	if err != nil {
		return nil, fmt.Errorf("read admin media revision: %w", err)
	}

	if !found {
		var absent *model.AdminMediaRevision

		return absent, nil
	}

	summary, err := wireMediaTextEntry(revision.Summary)
	if err != nil {
		return nil, err
	}

	description, caption := wireOptionalMediaText(revision.Text)
	result := &model.AdminMediaRevision{
		Summary: &summary, RestoredFrom: nil, Alt: revision.Text.Alt(), Description: description, Caption: caption,
	}

	if source := revision.RestoredFrom; source != nil {
		result.RestoredFrom = wireMediaTextHead(*source)
	}

	return result, nil
}

func coreMediaTextScope(input model.MediaTextScope) application.MediaTextScope {
	mediaID, _ := identifier.FromBytes(input.ID)

	return application.MediaTextScope{MediaID: mediaID, Locale: coreLocale(input.Locale)}
}

func wireMediaTextHead(head application.MetadataHead) *model.MediaTextHead {
	return &model.MediaTextHead{RevisionID: head.RevisionID.Bytes(), Version: strconv.FormatInt(head.Version, 10)}
}

func wireMediaTextEntry(entry application.MetadataHistoryEntry) (model.MediaTextHistoryEntry, error) {
	action, err := wireMetadataAction(entry.Action)
	if err != nil {
		return model.MediaTextHistoryEntry{}, err
	}

	return model.MediaTextHistoryEntry{
		Head: wireMediaTextHead(entry.Head), Action: action, CreatedAt: entry.CreatedAt,
	}, nil
}

func wireOptionalMediaText(text media.LocalizedText) (*string, *string) {
	var description, caption *string

	if value, present := text.Description(); present {
		description = &value
	}

	if value, present := text.Caption(); present {
		caption = &value
	}

	return description, caption
}

func mediaTextHistoryComplexity(child int, _ model.MediaTextScope, first int, _ *string) int {
	return metadataPageComplexity(child, first, application.MaxMediaHistoryPageSize)
}
