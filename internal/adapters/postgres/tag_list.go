package postgres

import (
	"context"
	"fmt"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

// ListAdminTags reads one bounded tag index page with exact stored titles.
func (reader *AdminTagReader) ListAdminTags(
	ctx context.Context, code locale.Code, after identifier.ID, limit int32,
) ([]application.AdminTagListEntry, error) {
	rows, err := reader.queries.ListAdminTags(ctx, sqlgen.ListAdminTagsParams{
		Locale: string(code), AfterID: authorSQLUUID(after), PageSize: limit,
	})
	if err != nil {
		return nil, fmt.Errorf("read tag index: %w", connectionError{cause: err})
	}

	entries := make([]application.AdminTagListEntry, 0, len(rows))

	for _, row := range rows {
		tagID, err := identifier.FromBytes(row.ID.Bytes)
		if err != nil || !row.ID.Valid || !tagID.IsV7() {
			return nil, errAdminTagRow
		}

		name, err := content.NewTagIdentifier(row.Identifier)
		if err != nil {
			return nil, fmt.Errorf("map tag index identifier: %w", err)
		}

		entry := application.AdminTagListEntry{ID: tagID, Identifier: name, Title: nil, Retired: row.DeletedAt.Valid}
		if row.Title.Valid {
			entry.Title = &row.Title.String
		}

		entries = append(entries, entry)
	}

	return entries, nil
}
