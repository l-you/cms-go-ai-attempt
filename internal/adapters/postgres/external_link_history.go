package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

// ListExternalLinkHistory reads immutable summaries for one shared or localized scope.
func (reader *AdminExternalLinkReader) ListExternalLinkHistory(
	ctx context.Context, linkID identifier.ID, code locale.Code, beforeVersion int64, limit int32,
) ([]application.MetadataHistoryEntry, error) {
	rows, err := reader.queries.ListExternalLinkHistory(ctx, sqlgen.ListExternalLinkHistoryParams{
		LinkID: authorSQLUUID(linkID), Locale: pgtype.Text{String: string(code), Valid: code != ""},
		BeforeVersion: pgtype.Int8{Int64: beforeVersion, Valid: beforeVersion > 0}, PageSize: limit,
	})
	if err != nil {
		return nil, fmt.Errorf("list external link history: %w", connectionError{cause: err})
	}

	return mapMetadataHistory(rows)
}
