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

var errPublicAuthorRow = errors.New("invalid public author row")

// PublicAuthorReader reads only public author projection fields.
type PublicAuthorReader struct{ queries *sqlgen.Queries }

// NewPublicAuthorReader uses the bounded API database pool.
func NewPublicAuthorReader(database sqlgen.DBTX) *PublicAuthorReader {
	return &PublicAuthorReader{queries: sqlgen.New(database)}
}

// FindPublicAuthor reads a live author and its exact enabled locale in one statement.
func (reader *PublicAuthorReader) FindPublicAuthor(
	ctx context.Context, slug string, code locale.Code,
) (application.PublicAuthor, bool, error) {
	row, err := reader.queries.FindPublicAuthor(ctx, sqlgen.FindPublicAuthorParams{
		Slug: slug, Locale: string(code),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		var absent application.PublicAuthor

		return absent, false, nil
	}

	if err != nil {
		return application.PublicAuthor{}, false, fmt.Errorf("read public author: %w", connectionError{cause: err})
	}

	author, err := publicAuthorFromRow(row, code)

	return author, err == nil, err
}

func publicAuthorFromRow(row sqlgen.FindPublicAuthorRow, code locale.Code) (application.PublicAuthor, error) {
	authorID, err := identifier.FromBytes(row.ID.Bytes)
	if err != nil || !row.ID.Valid || !authorID.IsV7() {
		return application.PublicAuthor{}, errPublicAuthorRow
	}

	var avatar identifier.ID

	if row.AvatarID.Valid {
		avatar, err = identifier.FromBytes(row.AvatarID.Bytes)
		if err != nil || !avatar.IsV7() {
			return application.PublicAuthor{}, errPublicAuthorRow
		}
	}

	var bio *string

	if row.Bio.Valid {
		bio = &row.Bio.String
	}

	translation, err := content.NewAuthorTranslation(code, row.Name, bio)
	if err != nil {
		return application.PublicAuthor{}, fmt.Errorf("map public author translation: %w", err)
	}

	return application.PublicAuthor{ID: authorID, Slug: row.Slug, AvatarID: avatar, Translation: translation}, nil
}
