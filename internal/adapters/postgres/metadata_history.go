package postgres

import (
	"errors"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/application"
)

var errMetadataHistoryRow = errors.New("invalid metadata history row")

func mapMetadataHistory[Row sqlgen.ListSharedAuthorHistoryRow | sqlgen.ListLocalizedAuthorHistoryRow |
	sqlgen.ListTagHistoryRow | sqlgen.ListExternalLinkHistoryRow | sqlgen.ListMediaHistoryRow](
	rows []Row,
) ([]application.MetadataHistoryEntry, error) {
	entries := make([]application.MetadataHistoryEntry, 0, len(rows))

	for _, result := range rows {
		row := sqlgen.ListSharedAuthorHistoryRow(result)

		entry, err := metadataHistoryEntry(row.ID, row.RowVersion, row.CreatedAt, row.Action)
		if err != nil {
			return nil, err
		}

		entries = append(entries, entry)
	}

	return entries, nil
}

func metadataHistoryEntry(
	revisionID pgtype.UUID, version int64, createdAt pgtype.Timestamptz, storedAction int16,
) (application.MetadataHistoryEntry, error) {
	head, err := authorReadHead(revisionID, version)
	if err != nil {
		return application.MetadataHistoryEntry{}, err
	}

	action := application.MetadataAction(storedAction)
	if !createdAt.Valid || action < application.MetadataCreate || action > application.MetadataDelete {
		return application.MetadataHistoryEntry{}, errMetadataHistoryRow
	}

	return application.MetadataHistoryEntry{Head: head, Action: action, CreatedAt: createdAt.Time}, nil
}
