package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

var errAdminExternalLinkIndexRow = errors.New("invalid external-link index row")

// ListAdminExternalLinks reads one bounded external-link index page with exact stored titles.
func (reader *AdminExternalLinkReader) ListAdminExternalLinks(
	ctx context.Context, code locale.Code, after identifier.ID, limit int32,
) ([]application.AdminExternalLinkListEntry, error) {
	rows, err := reader.queries.ListAdminExternalLinks(ctx, sqlgen.ListAdminExternalLinksParams{
		Locale: string(code), AfterID: authorSQLUUID(after), PageSize: limit,
	})
	if err != nil {
		return nil, fmt.Errorf("read external-link index: %w", connectionError{cause: err})
	}

	entries := make([]application.AdminExternalLinkListEntry, 0, len(rows))

	for _, row := range rows {
		entry, mapErr := externalLinkListEntry(row)
		if mapErr != nil {
			return nil, mapErr
		}

		entries = append(entries, entry)
	}

	return entries, nil
}

func externalLinkListEntry(row sqlgen.ListAdminExternalLinksRow) (application.AdminExternalLinkListEntry, error) {
	linkID, err := identifier.FromBytes(row.ID.Bytes)
	if err != nil || !row.ID.Valid || !linkID.IsV7() {
		return application.AdminExternalLinkListEntry{}, errAdminExternalLinkIndexRow
	}

	target, err := content.NewExternalLinkTarget(row.TargetUrl)
	if err != nil {
		return application.AdminExternalLinkListEntry{}, fmt.Errorf("map external-link index target: %w", err)
	}

	entry := application.AdminExternalLinkListEntry{ID: linkID, Target: target, Title: nil, Retired: row.DeletedAt.Valid}
	if row.Title.Valid {
		entry.Title = &row.Title.String
	}

	return entry, nil
}
