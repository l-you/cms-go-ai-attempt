package graphql

import (
	"context"
	"fmt"
	"strconv"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/transport/graphql/model"
)

func (query *queryResolver) AdminAuthor(
	ctx context.Context, selector model.AdminAuthorSelector,
) (*model.AdminAuthor, error) {
	if query.adminAuthors == nil {
		return nil, internalFaultError{}
	}

	authorID, _ := identifier.FromBytes(selector.ID)
	code := coreLocale(selector.Locale)

	author, found, err := query.adminAuthors.ByID(ctx, currentAuthorization(ctx), authorID, code)
	if err != nil {
		return nil, fmt.Errorf("read editorial author: %w", err)
	}

	if !found {
		var absent *model.AdminAuthor

		return absent, nil
	}

	result := &model.AdminAuthor{
		ID: author.ID.Bytes(), Slug: author.Profile.Slug(), UserID: author.Profile.UserID().Bytes(),
		Avatar: wireAuthorAvatar(author.Profile.AvatarID()), Retired: author.Retired,
		Head: wireAuthorHead(author.Head), Translation: nil,
	}

	if translation := author.Translation; translation != nil {
		result.Translation = &model.AdminAuthorTranslation{
			Locale: selector.Locale, Name: translation.Text.Name(), Bio: nil, Head: wireAuthorHead(translation.Head),
		}
		if bio, ok := translation.Text.Bio(); ok {
			result.Translation.Bio = &bio
		}
	}

	return result, nil
}

func wireAuthorAvatar(avatar identifier.ID) *model.PublicAuthorAvatar {
	if !avatar.IsV7() {
		return nil
	}

	return &model.PublicAuthorAvatar{ID: avatar.Bytes()}
}

func wireAuthorHead(head application.AuthorHead) *model.AuthorHead {
	return &model.AuthorHead{RevisionID: head.RevisionID.Bytes(), Version: strconv.FormatInt(head.Version, 10)}
}
