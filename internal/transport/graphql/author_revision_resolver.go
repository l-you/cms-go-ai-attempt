package graphql

import (
	"context"
	"fmt"

	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/transport/graphql/model"
)

func (query *queryResolver) AdminAuthorRevision(
	ctx context.Context, selector model.AuthorRevisionSelector,
) (*model.AdminAuthorRevision, error) {
	if query.adminAuthors == nil {
		return nil, internalFaultError{}
	}

	revisionID, _ := identifier.FromBytes(selector.RevisionID)

	revision, found, err := query.adminAuthors.Revision(
		ctx, currentAuthorization(ctx), coreAuthorHistoryScope(*selector.Scope), revisionID,
	)
	if err != nil {
		return nil, fmt.Errorf("read editorial author revision: %w", err)
	}

	if !found {
		var absent *model.AdminAuthorRevision

		return absent, nil
	}

	summary, err := wireAuthorHistoryEntry(revision.Summary)
	if err != nil {
		return nil, err
	}

	result := &model.AdminAuthorRevision{Summary: &summary, RestoredFrom: nil, Shared: nil, Translation: nil}
	if source := revision.RestoredFrom; source != nil {
		result.RestoredFrom = wireAuthorHead(*source)
	}

	if shared := revision.Shared; shared != nil {
		result.Shared = &model.AuthorSharedSnapshot{
			Slug: shared.Profile.Slug(), UserID: shared.Profile.UserID().Bytes(),
			Avatar: wireAuthorAvatar(shared.Profile.AvatarID()), Retired: shared.Retired,
		}
	}

	if text := revision.Translation; text != nil {
		code, err := wireLocale(text.Locale())
		if err != nil {
			return nil, err
		}

		result.Translation = &model.AuthorTranslationSnapshot{Locale: code, Name: text.Name(), Bio: nil}
		if bio, ok := text.Bio(); ok {
			result.Translation.Bio = &bio
		}
	}

	return result, nil
}
