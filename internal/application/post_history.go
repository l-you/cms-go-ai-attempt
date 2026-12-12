package application

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

// MaxPostHistoryPageSize bounds the number of post history entries per page.
const MaxPostHistoryPageSize = 100

// ErrInvalidPostHistoryRequest identifies invalid scopes, revisions and cursors.
var ErrInvalidPostHistoryRequest = errors.New("invalid post history request")

// PostRevisionOrigin identifies how a revision was produced.
type PostRevisionOrigin int16

// Stored revision origins retain their stable numeric values.
const (
	PostRevisionHuman  PostRevisionOrigin = 1
	PostRevisionAI     PostRevisionOrigin = 2
	PostRevisionImport PostRevisionOrigin = 3
)

// PostRevisionSaveKind identifies why a revision was saved.
type PostRevisionSaveKind int16

// Stored save kinds retain their stable numeric values.
const (
	PostRevisionAutosave PostRevisionSaveKind = 1
	PostRevisionManual   PostRevisionSaveKind = 2
	PostRevisionRestore  PostRevisionSaveKind = 3
	PostRevisionPublish  PostRevisionSaveKind = 4
)

// PostHistoryScope selects a post's shared history or one exact locale.
type PostHistoryScope struct {
	PostID identifier.ID
	Locale locale.Code
}

func (scope PostHistoryScope) cursorScope() metadataReadScope {
	return metadataReadScope{subject: postMetadataSubject, id: scope.PostID, locale: scope.Locale}
}

// PostHistoryEntry summarizes a retained revision without loading its body.
type PostHistoryEntry struct {
	Head               MetadataHead
	CreatedAt          time.Time
	Origin             PostRevisionOrigin
	SaveKind           PostRevisionSaveKind
	SourceRevisionID   identifier.ID
	SourceChangeID     identifier.ID
	IsCurrentDraft     bool
	IsCurrentPublished bool
}

// PostHistoryPage contains a bounded page and a scope-bound continuation.
type PostHistoryPage struct {
	Entries     []PostHistoryEntry
	EndCursor   *string
	HasNextPage bool
}

// PostHistorySnapshot contains the selected retained revision and its exact scope payload.
type PostHistorySnapshot struct {
	Head      MetadataHead
	Shared    *PostSharedHistorySnapshot
	Localized *PostLocalizedHistorySnapshot
}

// PostSharedHistorySnapshot contains the ordered shared relations.
type PostSharedHistorySnapshot struct {
	AuthorIDs  []identifier.ID
	TagIDs     []identifier.ID
	Attachment identifier.ID
}

// PostLocalizedHistorySnapshot contains content and SEO for one translation.
type PostLocalizedHistorySnapshot struct {
	Title            string
	Markdown         string
	Slug             string
	SEOTitle         *string
	SEODescription   *string
	SEOMedia         identifier.ID
	SourceRevisionID identifier.ID
}

// PostHistoryStore reads scoped post revisions and their snapshots.
type PostHistoryStore interface {
	ListPostHistory(ctx context.Context, scope PostHistoryScope, before int64, limit int32) ([]PostHistoryEntry, error)
	FindPostHistorySnapshot(
		ctx context.Context, scope PostHistoryScope, revisionID identifier.ID,
	) (PostHistorySnapshot, bool, error)
}

// PostHistory authorizes reads of retained editorial revisions.
type PostHistory struct{ store PostHistoryStore }

// NewPostHistory binds the post history read port.
func NewPostHistory(store PostHistoryStore) *PostHistory { return &PostHistory{store: store} }

// List returns one descending page of shared or exact-locale history.
func (service *PostHistory) List(
	ctx context.Context, authorization Authorization, scope PostHistoryScope, first int, after *string,
) (PostHistoryPage, error) {
	err := requireEditorialRead(ctx, authorization)
	if err != nil {
		return PostHistoryPage{}, err
	}

	cursorScope := scope.cursorScope()

	limit, valid := metadataPageLimit(first, MaxPostHistoryPageSize)
	if !valid || !cursorScope.valid() {
		return PostHistoryPage{}, ErrInvalidPostHistoryRequest
	}

	before, valid := decodeMetadataHistoryCursor(cursorScope, after)
	if !valid {
		return PostHistoryPage{}, ErrInvalidPostHistoryRequest
	}

	entries, err := service.store.ListPostHistory(ctx, scope, before.Version, limit)
	if err != nil {
		return PostHistoryPage{}, fmt.Errorf("read post history: %w", err)
	}

	page := PostHistoryPage{Entries: entries, EndCursor: nil, HasNextPage: len(entries) > first}
	if page.HasNextPage {
		page.Entries = entries[:first]
	}

	if len(page.Entries) != 0 {
		cursor := encodeMetadataHistoryCursor(cursorScope, page.Entries[len(page.Entries)-1].Head)
		page.EndCursor = &cursor
	}

	return page, nil
}

// Snapshot reads a retained revision within the requested post and scope.
func (service *PostHistory) Snapshot(
	ctx context.Context, authorization Authorization, scope PostHistoryScope, revisionID identifier.ID,
) (PostHistorySnapshot, bool, error) {
	err := requireEditorialRead(ctx, authorization)
	if err != nil {
		return PostHistorySnapshot{}, false, err
	}

	if !scope.cursorScope().valid() || !revisionID.IsV7() {
		return PostHistorySnapshot{}, false, ErrInvalidPostHistoryRequest
	}

	snapshot, found, err := service.store.FindPostHistorySnapshot(ctx, scope, revisionID)
	if err != nil {
		return PostHistorySnapshot{}, false, fmt.Errorf("read post revision snapshot: %w", err)
	}

	return snapshot, found, nil
}
