package graphql

import (
	"context"
	"fmt"

	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/transport/graphql/model"
)

func (query *queryResolver) AdminTagRevision(
	ctx context.Context, selector model.TagRevisionSelector,
) (*model.AdminTagRevision, error) {
	if query.adminTags == nil {
		return nil, internalFaultError{}
	}

	revisionID, _ := identifier.FromBytes(selector.RevisionID)

	revision, found, err := query.adminTags.Revision(
		ctx, currentAuthorization(ctx), coreTagHistoryScope(*selector.Scope), revisionID,
	)
	if err != nil {
		return nil, fmt.Errorf("read editorial tag revision: %w", err)
	}

	if !found {
		var absent *model.AdminTagRevision

		return absent, nil
	}

	summary, err := wireTagHistoryEntry(revision.Summary)
	if err != nil {
		return nil, err
	}

	result := &model.AdminTagRevision{Summary: &summary, RestoredFrom: nil, Shared: nil, Translation: nil}
	if source := revision.RestoredFrom; source != nil {
		result.RestoredFrom = wireTagHead(*source)
	}

	if shared := revision.Shared; shared != nil {
		result.Shared = &model.TagSharedSnapshot{Identifier: shared.Identifier.String(), Retired: shared.Retired}
	}

	if text := revision.Translation; text != nil {
		code, err := wireLocale(text.Locale())
		if err != nil {
			return nil, err
		}

		result.Translation = &model.TagTranslationSnapshot{Locale: code, Title: text.Title()}
	}

	return result, nil
}
