package application

import (
	"context"
	"fmt"

	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/identifier"
)

// PostPublicationLocale shows one exact current publication and its registry state.
type PostPublicationLocale struct {
	Head    content.PublishedLocaleHead
	Enabled bool
}

// PostPublication contains the complete current publication as seen by an editor.
type PostPublication struct {
	SharedRevisionID identifier.ID
	Locales          []PostPublicationLocale
}

// Publication reads all published heads with editor authorization.
func (editor *PostEditor) Publication(
	ctx context.Context, authorization Authorization, postID identifier.ID,
) (PostPublication, bool, error) {
	err := requireEditorialRead(ctx, authorization)
	if err != nil {
		return PostPublication{}, false, err
	}

	if !postID.IsV7() {
		var absent PostPublication

		return absent, false, nil
	}

	publication, found, err := editor.store.FindPostPublication(ctx, postID)
	if err != nil {
		return PostPublication{}, false, fmt.Errorf("read whole-post publication: %w", err)
	}

	return publication, found, nil
}
