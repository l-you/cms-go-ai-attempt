package postgres

import (
	"context"
	"fmt"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

// ListAdminAuthors reads one author index page and its exact-locale names in one statement.
func (reader *AdminAuthorReader) ListAdminAuthors(
	ctx context.Context, code locale.Code, after identifier.ID, limit int32,
) ([]application.AdminAuthorListEntry, error) {
	rows, err := reader.queries.ListAdminAuthors(ctx, sqlgen.ListAdminAuthorsParams{
		Locale: string(code), AfterID: authorSQLUUID(after), PageSize: limit,
	})
	if err != nil {
		return nil, fmt.Errorf("read author index: %w", connectionError{cause: err})
	}

	entries := make([]application.AdminAuthorListEntry, 0, len(rows))

	for _, row := range rows {
		authorID, err := identifier.FromBytes(row.ID.Bytes)
		if err != nil || !row.ID.Valid || !authorID.IsV7() {
			return nil, errAdminAuthorRow
		}

		entry := application.AdminAuthorListEntry{
			ID: authorID, Slug: row.Slug, Name: nil, Retired: row.DeletedAt.Valid,
		}
		if row.Name.Valid {
			entry.Name = &row.Name.String
		}

		entries = append(entries, entry)
	}

	return entries, nil
}
