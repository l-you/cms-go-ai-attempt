package postgres

import (
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/RevoTale/cms-go/internal/application"
)

type metadataRevisionHeader struct {
	summary      application.MetadataHistoryEntry
	restoredFrom *application.MetadataHead
}

func readMetadataRevisionHeader(
	revisionID pgtype.UUID, version int64, createdAt pgtype.Timestamptz, action int16,
	sourceID pgtype.UUID, sourceVersion pgtype.Int8,
) (metadataRevisionHeader, error) {
	entry, err := metadataHistoryEntry(revisionID, version, createdAt, action)
	if err != nil {
		return metadataRevisionHeader{}, err
	}

	result := metadataRevisionHeader{summary: entry, restoredFrom: nil}
	if entry.Action != application.MetadataRestore {
		return result, nil
	}

	if !sourceVersion.Valid || sourceVersion.Int64 >= version {
		return metadataRevisionHeader{}, errMetadataHistoryRow
	}

	source, err := authorReadHead(sourceID, sourceVersion.Int64)
	if err != nil {
		return metadataRevisionHeader{}, err
	}

	result.restoredFrom = &source

	return result, nil
}
