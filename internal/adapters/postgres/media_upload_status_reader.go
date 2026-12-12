package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/jobs"
)

// MediaUploadStatusReader reads actor-scoped upload metadata without object storage access.
type MediaUploadStatusReader struct{ queries *sqlgen.Queries }

// NewMediaUploadStatusReader binds the progress projection.
func NewMediaUploadStatusReader(database sqlgen.DBTX) *MediaUploadStatusReader {
	return &MediaUploadStatusReader{queries: sqlgen.New(database)}
}

// FindMediaUploadProgress loads the declaration, job and optional completion in one snapshot.
func (reader *MediaUploadStatusReader) FindMediaUploadProgress(
	ctx context.Context, actor, upload identifier.ID,
) (application.MediaUploadProgress, bool, error) {
	row, err := reader.queries.FindMediaUploadProgress(ctx, sqlgen.FindMediaUploadProgressParams{
		ActorID: authorSQLUUID(actor), UploadID: authorSQLUUID(upload),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		var absent application.MediaUploadProgress

		return absent, false, nil
	}

	if err != nil {
		return application.MediaUploadProgress{}, false,
			fmt.Errorf("read actor upload status: %w", connectionError{cause: err})
	}

	jobID, err := optionalEditorID(row.VerificationJobID)
	if err != nil {
		return application.MediaUploadProgress{}, false, err
	}

	mediumID, err := optionalEditorID(row.MediaID)
	if err != nil {
		return application.MediaUploadProgress{}, false, err
	}

	var jobState jobs.State

	if jobID.Valid() {
		jobState, err = jobs.ParseState(row.JobState)
		if err != nil {
			return application.MediaUploadProgress{}, false, application.ErrMediaUploadStatusUnavailable
		}
	}

	return application.MediaUploadProgress{
		Status: application.MediaUploadStatus{
			UploadID: upload, State: 0, ExpiresAt: row.ExpiresAt.Time, JobID: jobID, MediaID: mediumID,
		},
		JobState: jobState, Expired: row.Expired, Finalized: row.Finalized,
	}, true, nil
}
