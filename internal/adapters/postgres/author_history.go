package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/application"
)

// ListAuthorHistory returns summaries from exactly one shared or localized scope.
func (reader *AdminAuthorReader) ListAuthorHistory(
	ctx context.Context, scope application.AuthorHistoryScope, before application.AuthorHead, limit int32,
) ([]application.AuthorHistoryEntry, error) {
	authorID := authorSQLUUID(scope.AuthorID)
	beforeID := authorSQLUUID(before.RevisionID)
	version := pgtype.Int8{Int64: before.Version, Valid: before.Version > 0}

	if scope.Locale == "" {
		rows, err := reader.queries.ListSharedAuthorHistory(ctx, sqlgen.ListSharedAuthorHistoryParams{
			AuthorID: authorID, BeforeVersion: version, BeforeID: beforeID, PageSize: limit,
		})
		if err != nil {
			return nil, fmt.Errorf("list shared author history: %w", connectionError{cause: err})
		}

		return mapAuthorHistory(rows)
	}

	rows, err := reader.queries.ListLocalizedAuthorHistory(ctx, sqlgen.ListLocalizedAuthorHistoryParams{
		AuthorID: authorID, Locale: string(scope.Locale), BeforeVersion: version, BeforeID: beforeID, PageSize: limit,
	})
	if err != nil {
		return nil, fmt.Errorf("list localized author history: %w", connectionError{cause: err})
	}

	return mapAuthorHistory(rows)
}

func mapAuthorHistory[Row sqlgen.ListSharedAuthorHistoryRow | sqlgen.ListLocalizedAuthorHistoryRow](
	rows []Row,
) ([]application.AuthorHistoryEntry, error) {
	entries := make([]application.AuthorHistoryEntry, 0, len(rows))

	for _, result := range rows {
		row := sqlgen.ListSharedAuthorHistoryRow(result)

		entry, err := authorHistoryEntry(row.ID, row.RowVersion, row.CreatedAt, row.Action)
		if err != nil {
			return nil, err
		}

		entries = append(entries, entry)
	}

	return entries, nil
}

func authorHistoryEntry(
	revisionID pgtype.UUID, version int64, createdAt pgtype.Timestamptz, storedAction int16,
) (application.AuthorHistoryEntry, error) {
	head, err := authorReadHead(revisionID, version)
	if err != nil {
		return application.AuthorHistoryEntry{}, err
	}

	action := application.MetadataAction(storedAction)
	if !createdAt.Valid || action < application.MetadataCreate || action > application.MetadataDelete {
		return application.AuthorHistoryEntry{}, errAdminAuthorRow
	}

	return application.AuthorHistoryEntry{Head: head, Action: action, CreatedAt: createdAt.Time}, nil
}
