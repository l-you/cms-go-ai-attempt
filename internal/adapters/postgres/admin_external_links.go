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

// AdminExternalLinkReader reads protected current link metadata.
type AdminExternalLinkReader struct{ queries *sqlgen.Queries }

// NewAdminExternalLinkReader uses the bounded API database pool.
func NewAdminExternalLinkReader(database sqlgen.DBTX) *AdminExternalLinkReader {
	return &AdminExternalLinkReader{queries: sqlgen.New(database)}
}

// FindAdminExternalLink includes retired links and exact stored titles for disabled locales.
func (reader *AdminExternalLinkReader) FindAdminExternalLink(
	ctx context.Context, linkID identifier.ID, code locale.Code,
) (application.AdminExternalLink, bool, error) {
	row, err := reader.queries.FindAdminExternalLink(ctx, sqlgen.FindAdminExternalLinkParams{
		ID: authorSQLUUID(linkID), Locale: string(code),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		var absent application.AdminExternalLink

		return absent, false, nil
	}

	if err != nil {
		return application.AdminExternalLink{}, false, fmt.Errorf("read editorial link: %w", connectionError{cause: err})
	}

	link, err := adminExternalLinkFromRow(linkID, code, row)

	return link, err == nil, err
}

func adminExternalLinkFromRow(
	linkID identifier.ID, code locale.Code, row sqlgen.FindAdminExternalLinkRow,
) (application.AdminExternalLink, error) {
	target, err := content.NewExternalLinkTarget(row.TargetUrl)
	if err != nil {
		return application.AdminExternalLink{}, fmt.Errorf("map editorial link target: %w", err)
	}

	head, err := authorReadHead(row.CurrentRevisionID, row.RowVersion)
	if err != nil {
		return application.AdminExternalLink{}, err
	}

	translation, err := adminExternalLinkTranslation(row, code)
	if err != nil {
		return application.AdminExternalLink{}, err
	}

	return application.AdminExternalLink{
		ID: linkID, Target: target, Retired: row.DeletedAt.Valid, Head: head, Translation: translation,
	}, nil
}

func adminExternalLinkTranslation(
	row sqlgen.FindAdminExternalLinkRow, code locale.Code,
) (*application.AdminExternalLinkTranslation, error) {
	head, found, err := optionalTitleHead(row.LocaleRevisionID, row.LocaleVersion, row.Title)
	if err != nil {
		return nil, err
	}

	if !found {
		var absent *application.AdminExternalLinkTranslation

		return absent, nil
	}

	text, err := content.NewExternalLinkTranslation(code, row.Title.String)
	if err != nil {
		return nil, fmt.Errorf("map editorial link title: %w", err)
	}

	return &application.AdminExternalLinkTranslation{Text: text, Head: head}, nil
}
