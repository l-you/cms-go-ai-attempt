package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

var errPublicTagRow = errors.New("invalid public tag row")

// PublicTagReader reads only fields eligible for public delivery.
type PublicTagReader struct{ queries *sqlgen.Queries }

// NewPublicTagReader uses the bounded API database pool.
func NewPublicTagReader(database sqlgen.DBTX) *PublicTagReader {
	return &PublicTagReader{queries: sqlgen.New(database)}
}

// FindPublicTag reads one live tag with an exact case-sensitive identifier and enabled locale.
func (reader *PublicTagReader) FindPublicTag(
	ctx context.Context, name content.TagIdentifier, code locale.Code,
) (application.PublicTag, bool, error) {
	row, err := reader.queries.FindPublicTag(ctx, sqlgen.FindPublicTagParams{
		Identifier: name.String(), Locale: string(code),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		var absent application.PublicTag

		return absent, false, nil
	}

	if err != nil {
		return application.PublicTag{}, false, fmt.Errorf("read public tag: %w", connectionError{cause: err})
	}

	tag, err := publicTagFromRow(row, code)

	return tag, err == nil, err
}

func publicTagFromRow(row sqlgen.FindPublicTagRow, code locale.Code) (application.PublicTag, error) {
	tagID, err := identifier.FromBytes(row.ID.Bytes)
	if err != nil || !row.ID.Valid || !tagID.IsV7() {
		return application.PublicTag{}, errPublicTagRow
	}

	name, err := content.NewTagIdentifier(row.Identifier)
	if err != nil {
		return application.PublicTag{}, fmt.Errorf("map public tag identifier: %w", err)
	}

	text, err := content.NewTagTranslation(code, row.Title)
	if err != nil {
		return application.PublicTag{}, fmt.Errorf("map public tag title: %w", err)
	}

	return application.PublicTag{ID: tagID, Identifier: name, Translation: text}, nil
}
