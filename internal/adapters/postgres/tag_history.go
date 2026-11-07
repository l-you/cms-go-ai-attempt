package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/application"
)

// ListTagHistory returns immutable summaries from one exact shared or localized scope.
func (reader *AdminTagReader) ListTagHistory(
	ctx context.Context, scope application.TagHistoryScope, before application.MetadataHead, limit int32,
) ([]application.TagHistoryEntry, error) {
	rows, err := reader.queries.ListTagHistory(ctx, sqlgen.ListTagHistoryParams{
		TagID: authorSQLUUID(scope.TagID), Locale: pgtype.Text{String: string(scope.Locale), Valid: scope.Locale != ""},
		BeforeVersion: pgtype.Int8{Int64: before.Version, Valid: before.Version > 0},
		BeforeID:      authorSQLUUID(before.RevisionID), PageSize: limit,
	})
	if err != nil {
		return nil, fmt.Errorf("list tag history: %w", connectionError{cause: err})
	}

	return mapMetadataHistory(rows)
}
