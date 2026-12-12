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
	"github.com/RevoTale/cms-go/internal/core/locale"
	"github.com/RevoTale/cms-go/internal/core/media"
)

// PublicMediaReader reads media metadata through the restricted API grants.
type PublicMediaReader struct{ queries *sqlgen.Queries }

// NewPublicMediaReader binds the generated exact-locale query.
func NewPublicMediaReader(database sqlgen.DBTX) *PublicMediaReader {
	return &PublicMediaReader{queries: sqlgen.New(database)}
}

// FindPublicMedia reads one visible media record and its current translation.
func (reader *PublicMediaReader) FindPublicMedia(
	ctx context.Context, mediaID identifier.ID, code locale.Code,
) (application.PublicMedia, bool, error) {
	row, err := reader.queries.FindPublicMedia(ctx, sqlgen.FindPublicMediaParams{
		MediaID: authorSQLUUID(mediaID), Locale: string(code),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		var absent application.PublicMedia

		return absent, false, nil
	}

	if err != nil {
		return application.PublicMedia{}, false, fmt.Errorf("read public media: %w", connectionError{cause: err})
	}

	text, err := decodeMediaText(row.AltText, row.Description, row.Caption)
	if err != nil {
		return application.PublicMedia{}, false, err
	}

	return application.PublicMedia{
		ID: mediaID, Text: text, MIME: row.MimeType, ByteLength: row.ByteLength, Width: row.Width, Height: row.Height,
	}, true, nil
}

func decodeMediaText(alt string, storedDescription, storedCaption pgtype.Text) (media.LocalizedText, error) {
	var description, caption *string

	if storedDescription.Valid {
		description = &storedDescription.String
	}

	if storedCaption.Valid {
		caption = &storedCaption.String
	}

	text, err := media.NewLocalizedText(alt, description, caption)
	if err != nil {
		return media.LocalizedText{}, fmt.Errorf("decode media text: %w", err)
	}

	return text, nil
}
