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
)

// FindTagRevision reads one immutable snapshot and its exact same-scope restore source.
func (reader *AdminTagReader) FindTagRevision(
	ctx context.Context, scope application.TagHistoryScope, revisionID identifier.ID,
) (application.TagRevision, bool, error) {
	var (
		revision application.TagRevision
		err      error
	)

	if scope.Locale == "" {
		revision, err = reader.findSharedTagRevision(ctx, scope.TagID, revisionID)
	} else {
		revision, err = reader.findLocalizedTagRevision(ctx, scope, revisionID)
	}

	if errors.Is(err, pgx.ErrNoRows) {
		return revision, false, nil
	}

	if err != nil {
		return application.TagRevision{}, false, fmt.Errorf("read tag revision: %w", connectionError{cause: err})
	}

	return revision, true, nil
}

func (reader *AdminTagReader) findSharedTagRevision(
	ctx context.Context, tagID, revisionID identifier.ID,
) (application.TagRevision, error) {
	row, err := reader.queries.FindSharedTagRevision(ctx, sqlgen.FindSharedTagRevisionParams{
		TagID: authorSQLUUID(tagID), RevisionID: authorSQLUUID(revisionID),
	})
	if err != nil {
		return application.TagRevision{}, fmt.Errorf("read shared tag revision: %w", err)
	}

	name, err := content.NewTagIdentifier(row.Identifier)
	if err != nil {
		return application.TagRevision{}, fmt.Errorf("map tag revision identifier: %w", err)
	}

	header, err := readMetadataRevisionHeader(
		row.ID, row.RowVersion, row.CreatedAt, row.Action, row.SourceID, row.SourceVersion,
	)
	if err != nil {
		return application.TagRevision{}, err
	}

	return application.TagRevision{
		Summary: header.summary, RestoredFrom: header.restoredFrom, Translation: nil,
		Shared: &application.TagSharedSnapshot{Identifier: name, Retired: row.DeletedAt.Valid},
	}, nil
}

func (reader *AdminTagReader) findLocalizedTagRevision(
	ctx context.Context, scope application.TagHistoryScope, revisionID identifier.ID,
) (application.TagRevision, error) {
	row, err := reader.queries.FindLocalizedTagRevision(ctx, sqlgen.FindLocalizedTagRevisionParams{
		TagID: authorSQLUUID(scope.TagID), Locale: string(scope.Locale), RevisionID: authorSQLUUID(revisionID),
	})
	if err != nil {
		return application.TagRevision{}, fmt.Errorf("read localized tag revision: %w", err)
	}

	text, err := content.NewTagTranslation(scope.Locale, row.Title)
	if err != nil {
		return application.TagRevision{}, fmt.Errorf("map tag revision title: %w", err)
	}

	header, err := readMetadataRevisionHeader(
		row.ID, row.RowVersion, row.CreatedAt, row.Action, row.SourceID, row.SourceVersion,
	)
	if err != nil {
		return application.TagRevision{}, err
	}

	return application.TagRevision{
		Summary: header.summary, RestoredFrom: header.restoredFrom, Shared: nil, Translation: &text,
	}, nil
}
