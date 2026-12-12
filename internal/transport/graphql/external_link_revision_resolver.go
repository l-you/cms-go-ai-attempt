package graphql

import (
	"context"
	"fmt"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/transport/graphql/model"
)

func (query *queryResolver) AdminExternalLinkRevision(
	ctx context.Context, selector model.ExternalLinkRevisionSelector,
) (*model.AdminExternalLinkRevision, error) {
	if query.adminLinks == nil {
		return nil, internalFaultError{}
	}

	revisionID, _ := identifier.FromBytes(selector.RevisionID)

	revision, found, err := query.adminLinks.Revision(
		ctx, currentAuthorization(ctx), coreExternalLinkHistoryScope(*selector.Scope), revisionID,
	)
	if err != nil {
		return nil, fmt.Errorf("read editorial link revision: %w", err)
	}

	if !found {
		var absent *model.AdminExternalLinkRevision

		return absent, nil
	}

	return wireExternalLinkRevision(revision)
}

func wireExternalLinkRevision(revision application.ExternalLinkRevision) (*model.AdminExternalLinkRevision, error) {
	summary, err := wireExternalLinkHistoryEntry(revision.Summary)
	if err != nil {
		return nil, err
	}

	result := &model.AdminExternalLinkRevision{Summary: &summary, RestoredFrom: nil, Shared: nil, Translation: nil}
	if source := revision.RestoredFrom; source != nil {
		result.RestoredFrom = wireExternalLinkHead(*source)
	}

	if shared := revision.Shared; shared != nil {
		result.Shared = &model.ExternalLinkSharedSnapshot{TargetURL: shared.Target.String(), Retired: shared.Retired}
	}

	if text := revision.Translation; text != nil {
		code, err := wireLocale(text.Locale())
		if err != nil {
			return nil, err
		}

		result.Translation = &model.ExternalLinkTranslationSnapshot{Locale: code, Title: text.Title()}
	}

	return result, nil
}
