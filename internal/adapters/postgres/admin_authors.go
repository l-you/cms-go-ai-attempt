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

var errAdminAuthorRow = errors.New("invalid editorial author row")

// AdminAuthorReader maps the protected SQL author edit projection.
type AdminAuthorReader struct{ queries *sqlgen.Queries }

// NewAdminAuthorReader uses the bounded API database pool.
func NewAdminAuthorReader(database sqlgen.DBTX) *AdminAuthorReader {
	return &AdminAuthorReader{queries: sqlgen.New(database)}
}

// FindAdminAuthor loads shared fields with at most one exact stored translation.
func (reader *AdminAuthorReader) FindAdminAuthor(
	ctx context.Context, authorID identifier.ID, code locale.Code,
) (application.AdminAuthor, bool, error) {
	row, err := reader.queries.FindAdminAuthor(ctx, sqlgen.FindAdminAuthorParams{
		ID: authorSQLUUID(authorID), Locale: string(code),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		var absent application.AdminAuthor

		return absent, false, nil
	}

	if err != nil {
		return application.AdminAuthor{}, false, fmt.Errorf("read editorial author: %w", connectionError{cause: err})
	}

	author, err := adminAuthorFromRow(authorID, row, code)

	return author, err == nil, err
}

func adminAuthorFromRow(
	authorID identifier.ID, row sqlgen.FindAdminAuthorRow, code locale.Code,
) (application.AdminAuthor, error) {
	profile, err := authorReadProfile(row.Slug, row.UserID, row.AvatarID)
	if err != nil {
		return application.AdminAuthor{}, err
	}

	head, err := authorReadHead(row.CurrentRevisionID, row.RowVersion)
	if err != nil {
		return application.AdminAuthor{}, err
	}

	translation, err := adminAuthorTranslation(row, code)
	if err != nil {
		return application.AdminAuthor{}, err
	}

	return application.AdminAuthor{
		ID: authorID, Profile: profile, Retired: row.DeletedAt.Valid, Head: head, Translation: translation,
	}, nil
}

func adminAuthorTranslation(
	row sqlgen.FindAdminAuthorRow, code locale.Code,
) (*application.AdminAuthorTranslation, error) {
	if !row.LocaleRevisionID.Valid {
		var absent *application.AdminAuthorTranslation

		return absent, nil
	}

	if !row.LocaleVersion.Valid || !row.Name.Valid {
		return nil, errAdminAuthorRow
	}

	head, err := authorReadHead(row.LocaleRevisionID, row.LocaleVersion.Int64)
	if err != nil {
		return nil, err
	}

	text, err := authorReadText(code, row.Name.String, row.Bio)
	if err != nil {
		return nil, err
	}

	return &application.AdminAuthorTranslation{Text: text, Head: head}, nil
}

func authorReadProfile(slug string, userID, avatarID pgtype.UUID) (content.AuthorProfile, error) {
	user, err := identifier.FromBytes(userID.Bytes)
	if err != nil || !userID.Valid {
		return content.AuthorProfile{}, errAdminAuthorRow
	}

	var avatar identifier.ID

	if avatarID.Valid {
		avatar, err = identifier.FromBytes(avatarID.Bytes)
		if err != nil || !avatar.IsV7() {
			return content.AuthorProfile{}, errAdminAuthorRow
		}
	}

	profile, err := content.NewAuthorProfile(slug, user, avatar)
	if err != nil || profile.Slug() != slug {
		return content.AuthorProfile{}, errAdminAuthorRow
	}

	return profile, nil
}

func authorReadText(code locale.Code, name string, biography pgtype.Text) (content.AuthorTranslation, error) {
	var bio *string

	if biography.Valid {
		bio = &biography.String
	}

	text, err := content.NewAuthorTranslation(code, name, bio)
	if err != nil {
		return content.AuthorTranslation{}, fmt.Errorf("map editorial author translation: %w", err)
	}

	return text, nil
}

func authorReadHead(revision pgtype.UUID, version int64) (application.AuthorHead, error) {
	revisionID, err := identifier.FromBytes(revision.Bytes)
	if err != nil || !revision.Valid || !revisionID.IsV7() || version < 1 {
		return application.AuthorHead{}, errAdminAuthorRow
	}

	return application.AuthorHead{RevisionID: revisionID, Version: version}, nil
}
