package application

import (
	"context"
	"fmt"

	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/identity"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

// MetadataHead identifies an immutable metadata snapshot and its scope-local version.
type MetadataHead struct {
	RevisionID identifier.ID
	Version    int64
}

// AuthorHead is the metadata head used by existing author interfaces.
type AuthorHead = MetadataHead

// AdminAuthorTranslation pairs one stored translation with its optimistic edit head.
type AdminAuthorTranslation struct {
	Text content.AuthorTranslation
	Head AuthorHead
}

// AdminAuthor provides shared edit fields and the optional exact translation.
type AdminAuthor struct {
	ID          identifier.ID
	Profile     content.AuthorProfile
	Retired     bool
	Head        AuthorHead
	Translation *AdminAuthorTranslation
}

// AdminAuthorStore reads both author scopes from the same database snapshot.
type AdminAuthorStore interface {
	FindAdminAuthor(ctx context.Context, authorID identifier.ID, code locale.Code) (AdminAuthor, bool, error)
	ListAuthorHistory(
		ctx context.Context, scope AuthorHistoryScope, before AuthorHead, limit int32,
	) ([]AuthorHistoryEntry, error)
	ListAdminAuthors(
		ctx context.Context, code locale.Code, after identifier.ID, limit int32,
	) ([]AdminAuthorListEntry, error)
	FindAuthorRevision(
		ctx context.Context, scope AuthorHistoryScope, revisionID identifier.ID,
	) (AuthorRevision, bool, error)
}

// AdminAuthors owns editorial author reads and their authorization.
type AdminAuthors struct{ store AdminAuthorStore }

// NewAdminAuthors composes the protected author read use case.
func NewAdminAuthors(store AdminAuthorStore) *AdminAuthors {
	return &AdminAuthors{store: store}
}

// ByID reads an author only after verifying editorial revision access.
func (service *AdminAuthors) ByID(
	ctx context.Context, authorization Authorization, authorID identifier.ID, code locale.Code,
) (AdminAuthor, bool, error) {
	err := requireAuthorRead(ctx, authorization)
	if err != nil {
		return AdminAuthor{}, false, err
	}

	canonical, _ := locale.Parse(string(code))
	if canonical == "" || !authorID.IsV7() {
		var absent AdminAuthor

		return absent, false, nil
	}

	author, found, err := service.store.FindAdminAuthor(ctx, authorID, canonical)
	if err != nil {
		return AdminAuthor{}, false, fmt.Errorf("find editorial author: %w", err)
	}

	return author, found, nil
}

func requireAuthorRead(ctx context.Context, authorization Authorization) error {
	if authorization == nil {
		return errAuthConfiguration
	}

	_, err := authorization.Require(ctx, identity.ReadDrafts)
	if err != nil {
		return fmt.Errorf("authorize author read: %w", err)
	}

	return nil
}
