package application

import (
	"context"
	"fmt"

	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/identifier"
)

// AuthorSharedSnapshot contains the immutable shared profile fields.
type AuthorSharedSnapshot struct {
	Profile content.AuthorProfile
	Retired bool
}

// AuthorRevision contains one immutable author snapshot and its exact restore source, if present.
type AuthorRevision struct {
	Summary      AuthorHistoryEntry
	RestoredFrom *AuthorHead
	Shared       *AuthorSharedSnapshot
	Translation  *content.AuthorTranslation
}

// Revision reads one snapshot after authorizing access to editorial history.
func (service *AdminAuthors) Revision(
	ctx context.Context, authorization Authorization, scope AuthorHistoryScope, revisionID identifier.ID,
) (AuthorRevision, bool, error) {
	err := requireEditorialRead(ctx, authorization)
	if err != nil {
		return AuthorRevision{}, false, err
	}

	if !scope.valid() || !revisionID.IsV7() {
		var absent AuthorRevision

		return absent, false, nil
	}

	revision, found, err := service.store.FindAuthorRevision(ctx, scope, revisionID)
	if err != nil {
		return AuthorRevision{}, false, fmt.Errorf("find editorial author revision: %w", err)
	}

	return revision, found, nil
}
