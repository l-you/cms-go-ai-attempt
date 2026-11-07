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

var errAdminTagRow = errors.New("invalid editorial tag row")

// AdminTagReader maps the protected tag edit projection.
type AdminTagReader struct{ queries *sqlgen.Queries }

// NewAdminTagReader uses the bounded API database pool.
func NewAdminTagReader(database sqlgen.DBTX) *AdminTagReader {
	return &AdminTagReader{queries: sqlgen.New(database)}
}

// FindAdminTag includes retired tags and the exact stored locale, even when disabled.
func (reader *AdminTagReader) FindAdminTag(
	ctx context.Context, tagID identifier.ID, code locale.Code,
) (application.AdminTag, bool, error) {
	row, err := reader.queries.FindAdminTag(ctx, sqlgen.FindAdminTagParams{
		ID: authorSQLUUID(tagID), Locale: string(code),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		var absent application.AdminTag

		return absent, false, nil
	}

	if err != nil {
		return application.AdminTag{}, false, fmt.Errorf("read editorial tag: %w", connectionError{cause: err})
	}

	tag, err := adminTagFromRow(tagID, row, code)

	return tag, err == nil, err
}

func adminTagFromRow(
	tagID identifier.ID, row sqlgen.FindAdminTagRow, code locale.Code,
) (application.AdminTag, error) {
	name, err := content.NewTagIdentifier(row.Identifier)
	if err != nil {
		return application.AdminTag{}, fmt.Errorf("map editorial tag identifier: %w", err)
	}

	head, err := authorReadHead(row.CurrentRevisionID, row.RowVersion)
	if err != nil {
		return application.AdminTag{}, err
	}

	translation, err := adminTagTranslation(row, code)
	if err != nil {
		return application.AdminTag{}, err
	}

	return application.AdminTag{
		ID: tagID, Identifier: name, Retired: row.DeletedAt.Valid, Head: head, Translation: translation,
	}, nil
}

func adminTagTranslation(row sqlgen.FindAdminTagRow, code locale.Code) (*application.AdminTagTranslation, error) {
	if !row.LocaleRevisionID.Valid {
		var absent *application.AdminTagTranslation

		return absent, nil
	}

	if !row.LocaleVersion.Valid || !row.Title.Valid {
		return nil, errAdminTagRow
	}

	head, err := authorReadHead(row.LocaleRevisionID, row.LocaleVersion.Int64)
	if err != nil {
		return nil, err
	}

	text, err := content.NewTagTranslation(code, row.Title.String)
	if err != nil {
		return nil, fmt.Errorf("map editorial tag title: %w", err)
	}

	return &application.AdminTagTranslation{Text: text, Head: head}, nil
}
