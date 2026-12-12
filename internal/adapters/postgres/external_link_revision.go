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

// FindExternalLinkRevision loads one shared or localized immutable snapshot.
func (reader *AdminExternalLinkReader) FindExternalLinkRevision(
	ctx context.Context, scope application.ExternalLinkHistoryScope, revisionID identifier.ID,
) (application.ExternalLinkRevision, bool, error) {
	row, err := reader.queries.FindExternalLinkRevision(ctx, sqlgen.FindExternalLinkRevisionParams{
		LinkID: authorSQLUUID(scope.LinkID), RevisionID: authorSQLUUID(revisionID),
		Locale: pgtype.Text{String: string(scope.Locale), Valid: scope.Locale != ""},
	})
	if errors.Is(err, pgx.ErrNoRows) {
		var absent application.ExternalLinkRevision

		return absent, false, nil
	}

	if err != nil {
		return application.ExternalLinkRevision{}, false, fmt.Errorf("read link revision: %w", connectionError{cause: err})
	}

	revision, err := mapExternalLinkRevision(scope.Locale, row)

	return revision, err == nil, err
}

func mapExternalLinkRevision(
	code locale.Code, row sqlgen.FindExternalLinkRevisionRow,
) (application.ExternalLinkRevision, error) {
	header, err := readMetadataRevisionHeader(
		row.ID, row.RowVersion, row.CreatedAt, row.Action, row.SourceID, row.SourceVersion,
	)
	if err != nil {
		return application.ExternalLinkRevision{}, err
	}

	result := application.ExternalLinkRevision{
		Summary: header.summary, RestoredFrom: header.restoredFrom, Shared: nil, Translation: nil,
	}

	if code != "" {
		text, err := content.NewExternalLinkTranslation(code, row.SnapshotValue)
		if err != nil {
			return application.ExternalLinkRevision{}, fmt.Errorf("map link revision title: %w", err)
		}

		result.Translation = &text

		return result, nil
	}

	target, err := content.NewExternalLinkTarget(row.SnapshotValue)
	if err != nil {
		return application.ExternalLinkRevision{}, fmt.Errorf("map link revision target: %w", err)
	}

	result.Shared = &application.ExternalLinkSharedSnapshot{Target: target, Retired: row.Retired}

	return result, nil
}
