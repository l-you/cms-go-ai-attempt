package postgres

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/media"
)

// MediaDownloadReader resolves the current live file to a typed blob identity.
type MediaDownloadReader struct{ queries *sqlgen.Queries }

// NewMediaDownloadReader binds the bounded sqlc download identity query.
func NewMediaDownloadReader(database sqlgen.DBTX) *MediaDownloadReader {
	return &MediaDownloadReader{queries: sqlgen.New(database)}
}

// FindMediaDownloadBlob excludes retired media and reads no localized metadata.
func (reader *MediaDownloadReader) FindMediaDownloadBlob(
	ctx context.Context, mediaID identifier.ID,
) (media.BlobIdentity, bool, error) {
	var absent media.BlobIdentity

	row, err := reader.queries.FindMediaDownloadBlob(ctx, authorSQLUUID(mediaID))
	if errors.Is(err, pgx.ErrNoRows) {
		return absent, false, nil
	}

	if err != nil {
		return absent, false, fmt.Errorf("find live download blob: %w", connectionError{cause: err})
	}

	if len(row.Sha256Digest) != sha256.Size {
		return absent, false, media.ErrPayloadChecksum
	}

	blob, err := media.NewBlobIdentity([sha256.Size]byte(row.Sha256Digest), row.ByteLength)
	if err != nil {
		return absent, false, fmt.Errorf("decode download blob: %w", err)
	}

	return blob, true, nil
}
