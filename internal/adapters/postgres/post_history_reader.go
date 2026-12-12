package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
)

var errPostHistoryRow = errors.New("invalid post history row")

// PostHistoryReader reads retained revisions under the restricted API role.
type PostHistoryReader struct{ queries *sqlgen.Queries }

// NewPostHistoryReader binds the history queries.
func NewPostHistoryReader(database sqlgen.DBTX) *PostHistoryReader {
	return &PostHistoryReader{queries: sqlgen.New(database)}
}

// ListPostHistory reads one descending shared or localized scope.
func (reader *PostHistoryReader) ListPostHistory(
	ctx context.Context, scope application.PostHistoryScope, before int64, limit int32,
) ([]application.PostHistoryEntry, error) {
	postID := authorSQLUUID(scope.PostID)
	boundary := pgtype.Int8{Int64: before, Valid: before > 0}

	if scope.Locale == "" {
		rows, err := reader.queries.ListPostSharedHistory(ctx, sqlgen.ListPostSharedHistoryParams{
			PostID: postID, BeforeSequence: boundary, FetchLimit: limit,
		})
		if err != nil {
			return nil, fmt.Errorf("query shared post history: %w", connectionError{cause: err})
		}

		return mapPostHistoryEntries(rows, true)
	}

	rows, err := reader.queries.ListPostLocaleHistory(ctx, sqlgen.ListPostLocaleHistoryParams{
		PostID: postID, Locale: string(scope.Locale), BeforeSequence: boundary, FetchLimit: limit,
	})
	if err != nil {
		return nil, fmt.Errorf("query localized post history: %w", connectionError{cause: err})
	}

	return mapPostHistoryEntries(rows, false)
}

func mapPostHistoryEntries[Row sqlgen.ListPostSharedHistoryRow | sqlgen.ListPostLocaleHistoryRow](
	rows []Row, shared bool,
) ([]application.PostHistoryEntry, error) {
	entries := make([]application.PostHistoryEntry, 0, len(rows))

	for _, row := range rows {
		entry, err := mapPostHistoryEntry(sqlgen.ListPostSharedHistoryRow(row), shared)
		if err != nil {
			return nil, err
		}

		entries = append(entries, entry)
	}

	return entries, nil
}

func mapPostHistoryEntry(row sqlgen.ListPostSharedHistoryRow, shared bool) (application.PostHistoryEntry, error) {
	head, err := authorReadHead(row.RevisionID, row.Sequence)
	if err != nil {
		return application.PostHistoryEntry{}, err
	}

	origin, saveKind := application.PostRevisionOrigin(row.Origin), application.PostRevisionSaveKind(row.SaveKind)
	if !postHistoryEvidenceValid(row.CreatedAt, origin, saveKind) {
		return application.PostHistoryEntry{}, errPostHistoryRow
	}

	source, err := optionalEditorID(row.SourceID)
	if err != nil {
		return application.PostHistoryEntry{}, err
	}

	entry := application.PostHistoryEntry{
		Head: head, Origin: origin, SaveKind: saveKind, CreatedAt: row.CreatedAt.Time,
		IsCurrentDraft: row.IsCurrentDraft, IsCurrentPublished: row.IsCurrentPublished,
		SourceChangeID: identifier.ID{}, SourceRevisionID: identifier.ID{},
	}
	if shared {
		entry.SourceChangeID = source
	} else {
		entry.SourceRevisionID = source
	}

	return entry, nil
}

func postHistoryEvidenceValid(
	stamp pgtype.Timestamptz, origin application.PostRevisionOrigin, saveKind application.PostRevisionSaveKind,
) bool {
	return stamp.Valid && stamp.InfinityModifier == pgtype.Finite &&
		origin >= application.PostRevisionHuman && origin <= application.PostRevisionImport &&
		saveKind >= application.PostRevisionAutosave && saveKind <= application.PostRevisionPublish
}

// FindPostHistorySnapshot finds one retained revision in the requested scope.
func (reader *PostHistoryReader) FindPostHistorySnapshot(
	ctx context.Context, scope application.PostHistoryScope, revisionID identifier.ID,
) (application.PostHistorySnapshot, bool, error) {
	if scope.Locale == "" {
		return reader.findSharedPostSnapshot(ctx, scope.PostID, revisionID)
	}

	row, err := reader.queries.ReadPostLocaleHistorySnapshot(ctx, sqlgen.ReadPostLocaleHistorySnapshotParams{
		PostID: authorSQLUUID(scope.PostID), Locale: string(scope.Locale), RevisionID: authorSQLUUID(revisionID),
	})

	var absent application.PostHistorySnapshot

	if errors.Is(err, pgx.ErrNoRows) {
		return absent, false, nil
	}

	if err != nil {
		return absent, false, fmt.Errorf("query localized post snapshot: %w", connectionError{cause: err})
	}

	snapshot, err := localizedPostHistorySnapshot(row)

	return snapshot, err == nil, err
}

func localizedPostHistorySnapshot(
	row sqlgen.ReadPostLocaleHistorySnapshotRow,
) (application.PostHistorySnapshot, error) {
	head, err := authorReadHead(row.RevisionID, row.Sequence)
	if err != nil {
		return application.PostHistorySnapshot{}, err
	}

	media, err := optionalEditorID(row.SeoMediaID)
	if err != nil {
		return application.PostHistorySnapshot{}, err
	}

	source, err := optionalEditorID(row.SourceRevisionID)
	if err != nil {
		return application.PostHistorySnapshot{}, err
	}

	return application.PostHistorySnapshot{
		Head: head, Shared: nil, Localized: &application.PostLocalizedHistorySnapshot{
			Title: row.Title, Markdown: row.Markdown, Slug: row.Slug,
			SEOTitle: optionalEditorText(row.SeoTitle), SEODescription: optionalEditorText(row.SeoDescription),
			SEOMedia: media, SourceRevisionID: source,
		},
	}, nil
}

func (reader *PostHistoryReader) findSharedPostSnapshot(
	ctx context.Context, postID, revisionID identifier.ID,
) (application.PostHistorySnapshot, bool, error) {
	row, err := reader.queries.ReadPostSharedHistorySnapshot(ctx, sqlgen.ReadPostSharedHistorySnapshotParams{
		PostID: authorSQLUUID(postID), RevisionID: authorSQLUUID(revisionID),
	})

	var absent application.PostHistorySnapshot

	if errors.Is(err, pgx.ErrNoRows) {
		return absent, false, nil
	}

	if err != nil {
		return absent, false, fmt.Errorf("query shared post snapshot: %w", connectionError{cause: err})
	}

	snapshot, err := sharedPostHistorySnapshot(row)

	return snapshot, err == nil, err
}

func sharedPostHistorySnapshot(row sqlgen.ReadPostSharedHistorySnapshotRow) (application.PostHistorySnapshot, error) {
	head, err := authorReadHead(row.RevisionID, row.Sequence)
	if err != nil {
		return application.PostHistorySnapshot{}, err
	}

	attachment, err := optionalEditorID(row.AttachmentID)
	if err != nil {
		return application.PostHistorySnapshot{}, err
	}

	authors, err := decodeEditorIDs(row.AuthorIds)
	if err != nil {
		return application.PostHistorySnapshot{}, err
	}

	tags, err := decodeEditorIDs(row.TagIds)
	if err != nil {
		return application.PostHistorySnapshot{}, err
	}

	return application.PostHistorySnapshot{
		Head: head, Localized: nil,
		Shared: &application.PostSharedHistorySnapshot{AuthorIDs: authors, TagIDs: tags, Attachment: attachment},
	}, nil
}
