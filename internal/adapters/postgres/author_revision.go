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
)

// FindAuthorRevision returns one immutable snapshot and its same-scope restore source.
func (reader *AdminAuthorReader) FindAuthorRevision(
	ctx context.Context, scope application.AuthorHistoryScope, revisionID identifier.ID,
) (application.AuthorRevision, bool, error) {
	var (
		revision application.AuthorRevision
		err      error
	)

	if scope.Locale == "" {
		revision, err = reader.findSharedAuthorRevision(ctx, scope.AuthorID, revisionID)
	} else {
		revision, err = reader.findLocalizedAuthorRevision(ctx, scope, revisionID)
	}

	if errors.Is(err, pgx.ErrNoRows) {
		return revision, false, nil
	}

	if err != nil {
		return application.AuthorRevision{}, false, fmt.Errorf("read author revision: %w", connectionError{cause: err})
	}

	return revision, true, nil
}

func (reader *AdminAuthorReader) findSharedAuthorRevision(
	ctx context.Context, authorID, revisionID identifier.ID,
) (application.AuthorRevision, error) {
	row, err := reader.queries.FindSharedAuthorRevision(ctx, sqlgen.FindSharedAuthorRevisionParams{
		AuthorID: authorSQLUUID(authorID), RevisionID: authorSQLUUID(revisionID),
	})
	if err != nil {
		return application.AuthorRevision{}, fmt.Errorf("read shared revision: %w", err)
	}

	profile, err := authorReadProfile(row.Slug, row.UserID, row.AvatarID)
	if err != nil {
		return application.AuthorRevision{}, err
	}

	result, err := authorRevisionHeader(
		row.ID, row.RowVersion, row.CreatedAt, row.Action, row.SourceID, row.SourceVersion,
	)
	if err != nil {
		return application.AuthorRevision{}, err
	}

	result.Shared = &application.AuthorSharedSnapshot{Profile: profile, Retired: row.DeletedAt.Valid}

	return result, nil
}

func (reader *AdminAuthorReader) findLocalizedAuthorRevision(
	ctx context.Context, scope application.AuthorHistoryScope, revisionID identifier.ID,
) (application.AuthorRevision, error) {
	row, err := reader.queries.FindLocalizedAuthorRevision(ctx, sqlgen.FindLocalizedAuthorRevisionParams{
		AuthorID: authorSQLUUID(scope.AuthorID), Locale: string(scope.Locale), RevisionID: authorSQLUUID(revisionID),
	})
	if err != nil {
		return application.AuthorRevision{}, fmt.Errorf("read localized revision: %w", err)
	}

	text, err := authorReadText(scope.Locale, row.Name, row.Bio)
	if err != nil {
		return application.AuthorRevision{}, err
	}

	result, err := authorRevisionHeader(
		row.ID, row.RowVersion, row.CreatedAt, row.Action, row.SourceID, row.SourceVersion,
	)
	if err != nil {
		return application.AuthorRevision{}, err
	}

	result.Translation = &text

	return result, nil
}

func authorRevisionHeader(
	revisionID pgtype.UUID, version int64, createdAt pgtype.Timestamptz, action int16,
	sourceID pgtype.UUID, sourceVersion pgtype.Int8,
) (application.AuthorRevision, error) {
	entry, err := metadataHistoryEntry(revisionID, version, createdAt, action)
	if err != nil {
		return application.AuthorRevision{}, err
	}

	result := application.AuthorRevision{Summary: entry, RestoredFrom: nil, Shared: nil, Translation: nil}

	if entry.Action != application.MetadataRestore {
		return result, nil
	}

	if !sourceVersion.Valid || sourceVersion.Int64 >= version {
		return application.AuthorRevision{}, errAdminAuthorRow
	}

	source, err := authorReadHead(sourceID, sourceVersion.Int64)
	if err != nil {
		return application.AuthorRevision{}, err
	}

	result.RestoredFrom = &source

	return result, nil
}
