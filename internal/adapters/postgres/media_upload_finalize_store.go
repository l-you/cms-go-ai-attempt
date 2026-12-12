package postgres

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
)

// TransactMediaUploadFinalization uses the scoped API actor lock and commits before returning success.
func (store *MediaUploadIntentStore) TransactMediaUploadFinalization(
	ctx context.Context, work func(application.MediaUploadFinalizationTransaction) error,
) error {
	if store == nil || store.pool == nil || ctx == nil || work == nil {
		return errMediaUploadIntentStore
	}

	return transactLocalCommand(ctx, store.pool, func(queries *sqlgen.Queries) error {
		return work(&mediaUploadIntentTransaction{queries: queries})
	})
}

func (transaction *mediaUploadIntentTransaction) ReadMediaUploadFinalization(
	ctx context.Context, actor, command identifier.ID,
) (application.MediaUploadFinalizationState, error) {
	row, err := transaction.queries.ReadMediaUploadFinalization(ctx, sqlgen.ReadMediaUploadFinalizationParams{
		ActorID: authorSQLUUID(actor), CommandID: authorSQLUUID(command),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return application.MediaUploadFinalizationState{}, application.ErrMediaUploadNotFound
	}

	if err != nil {
		return application.MediaUploadFinalizationState{},
			fmt.Errorf("read upload declaration: %w", connectionError{cause: err})
	}

	return decodeMediaFinalizationState(row)
}

func decodeMediaFinalizationState(
	row sqlgen.ReadMediaUploadFinalizationRow,
) (application.MediaUploadFinalizationState, error) {
	upload, err := optionalEditorID(row.ID)
	if err != nil || !upload.IsV7() {
		return application.MediaUploadFinalizationState{}, errMediaUploadIntentStore
	}

	job, err := optionalEditorID(row.VerificationJobID)
	if err != nil || (row.ChecksumSha256 != nil && len(row.ChecksumSha256) != sha256.Size) {
		return application.MediaUploadFinalizationState{}, errMediaUploadIntentStore
	}

	var checksum [sha256.Size]byte

	copy(checksum[:], row.ChecksumSha256)

	return application.MediaUploadFinalizationState{
		UploadID: upload, JobID: job, Expired: row.Expired, ByteLength: row.ByteLength,
		ContentType: row.DeclaredMime, Checksum: checksum, HasChecksum: row.ChecksumSha256 != nil,
	}, nil
}

func (transaction *mediaUploadIntentTransaction) AcceptMediaUploadFinalization(
	ctx context.Context, upload, actor, command identifier.ID, observed application.MediaUploadObservation,
) (identifier.ID, error) {
	var digest []byte

	if observed.HasChecksum {
		digest = observed.Checksum[:]
	}

	row, err := transaction.queries.AcceptMediaUploadFinalization(ctx, sqlgen.AcceptMediaUploadFinalizationParams{
		UploadID: authorSQLUUID(upload), ActorID: authorSQLUUID(actor), CommandID: authorSQLUUID(command),
		ObservedLength: observed.ByteLength, ObservedMime: observed.ContentType, ObservedChecksum: digest,
		ObjectEtag: observed.ETag, ObjectVersion: pgtype.Text{String: observed.Version, Valid: observed.Version != ""},
	})
	if err != nil {
		return identifier.ID{}, mediaFinalizationStoreError(err)
	}

	job, err := optionalEditorID(row)
	if err != nil || !job.IsV7() {
		return identifier.ID{}, errMediaUploadIntentStore
	}

	return job, nil
}

func mediaFinalizationStoreError(err error) error {
	failure, found := errors.AsType[*pgconn.PgError](err)
	if found {
		switch failure.ConstraintName {
		case "media_upload_finalization_scope":
			return application.ErrMediaUploadNotFound
		case "media_upload_finalize_active_actor":
			return application.ErrForbidden
		case "media_upload_finalize_state":
			return application.ErrMediaUploadExpired
		case "media_upload_finalize_mismatch":
			return application.ErrMediaUploadObjectMismatch
		}
	}

	return fmt.Errorf("record upload observation: %w", connectionError{cause: err})
}
