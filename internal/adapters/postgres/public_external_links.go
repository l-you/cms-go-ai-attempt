package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

var errPublicExternalLinkRow = errors.New("invalid public external link row")

// PublicExternalLinkReader reads only the public link projection.
type PublicExternalLinkReader struct{ queries *sqlgen.Queries }

// NewPublicExternalLinkReader uses the bounded API database pool.
func NewPublicExternalLinkReader(database sqlgen.DBTX) *PublicExternalLinkReader {
	return &PublicExternalLinkReader{queries: sqlgen.New(database)}
}

// FindPublicExternalLink reads the link and its exact enabled translation in one query.
func (reader *PublicExternalLinkReader) FindPublicExternalLink(
	ctx context.Context, linkID identifier.ID, code locale.Code,
) (application.PublicExternalLink, bool, error) {
	key := pgtype.UUID{Bytes: linkID.Bytes(), Valid: linkID.IsV7()}

	row, err := reader.queries.FindPublicExternalLink(ctx, sqlgen.FindPublicExternalLinkParams{
		ID: key, Locale: string(code),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		var absent application.PublicExternalLink

		return absent, false, nil
	}

	if err != nil {
		return application.PublicExternalLink{}, false, fmt.Errorf("read link projection: %w", connectionError{cause: err})
	}

	if row.ID != key {
		return application.PublicExternalLink{}, false, errPublicExternalLinkRow
	}

	link, err := publicExternalLinkFromRow(linkID, code, row)

	return link, err == nil, err
}

func publicExternalLinkFromRow(
	linkID identifier.ID, code locale.Code, row sqlgen.FindPublicExternalLinkRow,
) (application.PublicExternalLink, error) {
	target, err := content.NewExternalLinkTarget(row.TargetUrl)
	if err != nil {
		return application.PublicExternalLink{}, fmt.Errorf("map public external link target: %w", err)
	}

	translation, err := content.NewExternalLinkTranslation(code, row.Title)
	if err != nil {
		return application.PublicExternalLink{}, fmt.Errorf("map public external link title: %w", err)
	}

	return application.PublicExternalLink{ID: linkID, Target: target, Translation: translation}, nil
}
