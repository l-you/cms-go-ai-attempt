package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

// ListAdminMedia loads one bounded page of live media and exact-locale text.
func (reader *AdminMediaReader) ListAdminMedia(
	ctx context.Context, code locale.Code, after identifier.ID, limit int32,
) ([]application.AdminMediaListEntry, error) {
	rows, err := reader.queries.ListAdminMedia(ctx, sqlgen.ListAdminMediaParams{
		Locale: string(code), AfterID: authorSQLUUID(after), PageSize: limit,
	})
	if err != nil {
		return nil, fmt.Errorf("read media index: %w", connectionError{cause: err})
	}

	entries := make([]application.AdminMediaListEntry, 0, len(rows))

	for _, row := range rows {
		entry, readErr := mediaListEntry(row)
		if readErr != nil {
			return nil, readErr
		}

		entries = append(entries, entry)
	}

	return entries, nil
}

func mediaListEntry(row sqlgen.ListAdminMediaRow) (application.AdminMediaListEntry, error) {
	mediaID, err := optionalEditorID(row.ID)
	if err != nil || !mediaID.IsV7() {
		return application.AdminMediaListEntry{}, errAdminAuthorRow
	}

	var alt *string
	if row.AltText.Valid {
		alt = &row.AltText.String
	}

	return application.AdminMediaListEntry{
		ID: mediaID, Filename: row.OriginalFilename, Alt: alt, MIME: row.MimeType, ByteLength: row.ByteLength,
		Width: row.Width, Height: row.Height,
	}, nil
}

// FindAdminMediaFile reads the same live projection by stable ID.
func (reader *AdminMediaReader) FindAdminMediaFile(
	ctx context.Context, scope application.MediaTextScope,
) (application.AdminMediaListEntry, bool, error) {
	row, err := reader.queries.FindAdminMediaFile(ctx, sqlgen.FindAdminMediaFileParams{
		MediaID: authorSQLUUID(scope.MediaID), Locale: string(scope.Locale),
	})

	var absent application.AdminMediaListEntry
	if errors.Is(err, pgx.ErrNoRows) {
		return absent, false, nil
	}

	if err != nil {
		return absent, false, fmt.Errorf("find media file: %w", connectionError{cause: err})
	}

	entry, err := mediaListEntry(sqlgen.ListAdminMediaRow(row))

	return entry, err == nil, err
}
