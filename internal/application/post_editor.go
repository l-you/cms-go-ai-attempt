package application

import (
	"context"
	"fmt"

	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

// PostEditorDraft contains the localized draft and the revision pointers from one read.
type PostEditorDraft struct {
	SharedDraft     MetadataHead
	Draft           MetadataHead
	SharedPublished identifier.ID
	Published       identifier.ID
	Title           string
	Markdown        string
	Slug            string
	SEOTitle        *string
	SEODescription  *string
	SEOMedia        identifier.ID
	AuthorIDs       []identifier.ID
	TagIDs          []identifier.ID
	Attachment      identifier.ID
}

// PostEditorStore loads one exact locale for a live post.
type PostEditorStore interface {
	FindPostDeletionToken(ctx context.Context, postID identifier.ID) (content.PostDeletionToken, bool, error)
	FindPostPublication(ctx context.Context, postID identifier.ID) (PostPublication, bool, error)
	FindPostEditorDraft(ctx context.Context, postID identifier.ID, code locale.Code) (PostEditorDraft, bool, error)
	ListPostIndex(
		ctx context.Context, filter PostIndexFilter, before PostIndexPosition, limit int32,
	) ([]PostIndexEntry, error)
}

// PostEditor owns authorization for draft reads.
type PostEditor struct{ store PostEditorStore }

// NewPostEditor binds the editor read port.
func NewPostEditor(store PostEditorStore) *PostEditor { return &PostEditor{store: store} }

// Draft checks editorial authority before resolving the requested post and locale.
func (editor *PostEditor) Draft(
	ctx context.Context, authorization Authorization, postID identifier.ID, code locale.Code,
) (PostEditorDraft, bool, error) {
	err := requireEditorialRead(ctx, authorization)
	if err != nil {
		return PostEditorDraft{}, false, err
	}

	canonical, _ := locale.Parse(string(code))
	if canonical == "" || !postID.IsV7() {
		var absent PostEditorDraft

		return absent, false, nil
	}

	draft, found, err := editor.store.FindPostEditorDraft(ctx, postID, canonical)
	if err != nil {
		return PostEditorDraft{}, false, fmt.Errorf("find post editor draft: %w", err)
	}

	return draft, found, nil
}
