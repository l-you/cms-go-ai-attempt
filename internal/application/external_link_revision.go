package application

import (
	"context"
	"fmt"

	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/identifier"
)

// ExternalLinkSharedSnapshot preserves the target and retirement state of one revision.
type ExternalLinkSharedSnapshot struct {
	Target  content.ExternalLinkTarget
	Retired bool
}

// ExternalLinkRevision contains an immutable snapshot and its same-scope restore source.
type ExternalLinkRevision struct {
	Summary      MetadataHistoryEntry
	RestoredFrom *MetadataHead
	Shared       *ExternalLinkSharedSnapshot
	Translation  *content.ExternalLinkTranslation
}

// Revision reads the exact snapshot after checking editorial authority.
func (service *AdminExternalLinks) Revision(
	ctx context.Context, authorization Authorization, scope ExternalLinkHistoryScope, revisionID identifier.ID,
) (ExternalLinkRevision, bool, error) {
	err := requireEditorialRead(ctx, authorization)
	if err != nil {
		return ExternalLinkRevision{}, false, err
	}

	selector := metadataReadScope{subject: externalLinkMetadataSubject, id: scope.LinkID, locale: scope.Locale}
	if !selector.valid() || !revisionID.IsV7() {
		var absent ExternalLinkRevision

		return absent, false, nil
	}

	revision, found, err := service.store.FindExternalLinkRevision(ctx, scope, revisionID)
	if err != nil {
		return ExternalLinkRevision{}, false, fmt.Errorf("find editorial link revision: %w", err)
	}

	return revision, found, nil
}
