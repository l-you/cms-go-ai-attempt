package application

import (
	"context"
	"fmt"

	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/identifier"
)

// DeletionToken exposes an exact live editorial snapshot under draft-read authority.
func (editor *PostEditor) DeletionToken(
	ctx context.Context, authorization Authorization, postID identifier.ID,
) (content.PostDeletionToken, bool, error) {
	err := requireEditorialRead(ctx, authorization)
	if err != nil {
		return content.PostDeletionToken{}, false, err
	}

	if !postID.IsV7() {
		return content.PostDeletionToken{}, false, nil
	}

	token, found, err := editor.store.FindPostDeletionToken(ctx, postID)
	if err != nil {
		return content.PostDeletionToken{}, false, fmt.Errorf("read editorial deletion token: %w", err)
	}

	return token, found, nil
}
