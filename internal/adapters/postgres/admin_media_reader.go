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

// AdminMediaReader binds restricted SQL media projections.
type AdminMediaReader struct{ queries *sqlgen.Queries }

// NewAdminMediaReader binds current and historical metadata queries.
func NewAdminMediaReader(database sqlgen.DBTX) *AdminMediaReader {
	return &AdminMediaReader{queries: sqlgen.New(database)}
}

// FindAdminMediaText returns the current head for an exact live scope.
func (reader *AdminMediaReader) FindAdminMediaText(
	ctx context.Context, scope application.MediaTextScope,
) (application.AdminMediaText, bool, error) {
	row, err := reader.queries.FindAdminMediaText(ctx, sqlgen.FindAdminMediaTextParams{
		MediaID: authorSQLUUID(scope.MediaID), Locale: string(scope.Locale),
	})

	var result application.AdminMediaText

	if errors.Is(err, pgx.ErrNoRows) {
		return result, false, nil
	}

	if err != nil {
		return result, false, fmt.Errorf("find media text: %w", connectionError{cause: err})
	}

	result.Head, err = authorReadHead(row.CurrentRevisionID, row.RowVersion)
	if err != nil {
		return result, false, err
	}

	result.Text, err = decodeMediaText(row.AltText, row.Description, row.Caption)

	return result, err == nil, err
}

// ListMediaHistory reads bounded immutable summaries for one scope.
func (reader *AdminMediaReader) ListMediaHistory(
	ctx context.Context, scope application.MediaTextScope, before application.MetadataHead, limit int32,
) ([]application.MetadataHistoryEntry, error) {
	rows, err := reader.queries.ListMediaHistory(ctx, sqlgen.ListMediaHistoryParams{
		MediaID: authorSQLUUID(scope.MediaID), Locale: string(scope.Locale),
		BeforeVersion: pgtype.Int8{Int64: before.Version, Valid: before.Version > 0},
		BeforeID:      authorSQLUUID(before.RevisionID), PageSize: limit,
	})
	if err != nil {
		return nil, fmt.Errorf("list media snapshots: %w", connectionError{cause: err})
	}

	return mapMetadataHistory(rows)
}

// FindMediaRevision reads one historical snapshot with its exact restore source.
func (reader *AdminMediaReader) FindMediaRevision(
	ctx context.Context, scope application.MediaTextScope, revisionID identifier.ID,
) (application.MediaTextRevision, bool, error) {
	row, err := reader.queries.FindMediaRevision(ctx, sqlgen.FindMediaRevisionParams{
		MediaID: authorSQLUUID(scope.MediaID), Locale: string(scope.Locale), RevisionID: authorSQLUUID(revisionID),
	})

	var result application.MediaTextRevision

	if errors.Is(err, pgx.ErrNoRows) {
		return result, false, nil
	}

	if err != nil {
		return result, false, fmt.Errorf("find media snapshot: %w", connectionError{cause: err})
	}

	header, err := readMetadataRevisionHeader(
		row.ID, row.RowVersion, row.CreatedAt, row.Action, row.SourceID, row.SourceVersion,
	)
	if err != nil {
		return result, false, err
	}

	result.Summary, result.RestoredFrom = header.summary, header.restoredFrom
	result.Text, err = decodeMediaText(row.AltText, row.Description, row.Caption)

	return result, err == nil, err
}
