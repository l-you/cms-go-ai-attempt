package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/identifier"
)

var errPostIndexRow = errors.New("invalid editorial post index row")

// ListPostIndex reads a bounded page under the restricted API role.
func (reader *PostEditorReader) ListPostIndex(
	ctx context.Context, filter application.PostIndexFilter, before application.PostIndexPosition, limit int32,
) ([]application.PostIndexEntry, error) {
	params := sqlgen.ListPostIndexParams{
		Locale: string(filter.Locale), Search: filter.Search, PageSize: limit,
		BeforeID: authorSQLUUID(before.ID),
		BeforeUpdatedAt: pgtype.Timestamptz{
			Time: before.UpdatedAt, Valid: before.ID.Valid(), InfinityModifier: pgtype.Finite,
		},
		Kind:      pgtype.Int2{Int16: int16(filter.Kind), Valid: filter.Kind != 0},
		Published: pgtype.Bool{Bool: false, Valid: false},
		AuthorID:  authorSQLUUID(filter.Author), TagID: authorSQLUUID(filter.Tag),
	}
	if filter.Published != nil {
		params.Published = pgtype.Bool{Bool: *filter.Published, Valid: true}
	}

	rows, err := reader.queries.ListPostIndex(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("query editorial post index: %w", connectionError{cause: err})
	}

	entries := make([]application.PostIndexEntry, 0, len(rows))

	for _, row := range rows {
		entry, mapErr := postIndexEntry(row)
		if mapErr != nil {
			return nil, mapErr
		}

		entries = append(entries, entry)
	}

	return entries, nil
}

func postIndexEntry(row sqlgen.ListPostIndexRow) (application.PostIndexEntry, error) {
	kind := content.PostKind(row.PostKind)

	postID, err := identifier.FromBytes(row.ID.Bytes)
	if err != nil || !row.ID.Valid || !postID.IsV7() || !row.UpdatedAt.Valid ||
		row.UpdatedAt.InfinityModifier != pgtype.Finite || (kind != content.KindShort && kind != content.KindLong) {
		return application.PostIndexEntry{}, errPostIndexRow
	}

	return application.PostIndexEntry{
		Position: application.PostIndexPosition{ID: postID, UpdatedAt: row.UpdatedAt.Time},
		Title:    row.Title, Slug: row.Slug, Kind: kind, Published: row.Published,
	}, nil
}
