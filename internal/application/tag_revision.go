package application

import (
	"context"
	"fmt"

	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/identifier"
)

// TagSharedSnapshot preserves the immutable identifier and retirement state.
type TagSharedSnapshot struct {
	Identifier content.TagIdentifier
	Retired    bool
}

// TagRevision contains exactly one shared or localized immutable snapshot.
type TagRevision struct {
	Summary      TagHistoryEntry
	RestoredFrom *MetadataHead
	Shared       *TagSharedSnapshot
	Translation  *content.TagTranslation
}

// Revision checks editorial authority before reading the exact immutable tag scope.
func (service *AdminTags) Revision(
	ctx context.Context, authorization Authorization, scope TagHistoryScope, revisionID identifier.ID,
) (TagRevision, bool, error) {
	err := requireEditorialRead(ctx, authorization)
	if err != nil {
		return TagRevision{}, false, err
	}

	if !scope.metadataScope().valid() || !revisionID.IsV7() {
		var absent TagRevision

		return absent, false, nil
	}

	revision, found, err := service.store.FindTagRevision(ctx, scope, revisionID)
	if err != nil {
		return TagRevision{}, false, fmt.Errorf("find editorial tag revision: %w", err)
	}

	return revision, found, nil
}
