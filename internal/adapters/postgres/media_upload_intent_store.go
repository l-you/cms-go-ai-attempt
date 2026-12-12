package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/identity"
	"github.com/RevoTale/cms-go/internal/core/media"
)

var errMediaUploadIntentStore = errors.New("invalid media upload store or receipt")

// MediaUploadIntentStore binds upload declaration transactions to the restricted API role.
type MediaUploadIntentStore struct{ pool *pgxpool.Pool }

// NewMediaUploadIntentStore binds a pool without running migrations or touching object storage.
func NewMediaUploadIntentStore(pool *pgxpool.Pool) *MediaUploadIntentStore {
	return &MediaUploadIntentStore{pool: pool}
}

// TransactMediaUploadIntent returns after PostgreSQL commits or rejects the declaration.
func (store *MediaUploadIntentStore) TransactMediaUploadIntent(
	ctx context.Context, work func(application.MediaUploadIntentTransaction) error,
) error {
	if store == nil || store.pool == nil || ctx == nil || work == nil {
		return errMediaUploadIntentStore
	}

	return transactLocalCommand(ctx, store.pool, func(queries *sqlgen.Queries) error {
		return work(&mediaUploadIntentTransaction{queries: queries})
	})
}

type mediaUploadIntentTransaction struct{ queries *sqlgen.Queries }

func (transaction *mediaUploadIntentTransaction) LockActor(
	ctx context.Context, actor identifier.ID,
) (identity.User, bool, error) {
	return lockLocalCommandUser(ctx, transaction.queries, actor)
}

func (transaction *mediaUploadIntentTransaction) InsertMediaUploadIntent(
	ctx context.Context, actor, command identifier.ID, metadata media.UploadMetadata, fingerprint [32]byte,
) (application.MediaUploadIntent, bool, error) {
	var checksum []byte

	if digest, present := metadata.SHA256(); present {
		checksum = digest[:]
	}

	code, initial := metadata.InitialText()
	description, hasDescription := initial.Description()
	caption, hasCaption := initial.Caption()

	row, err := transaction.queries.InsertMediaUploadIntent(ctx, sqlgen.InsertMediaUploadIntentParams{
		ActorID: authorSQLUUID(actor), CommandID: authorSQLUUID(command), RequestHash: fingerprint[:],
		Filename: metadata.Filename(), DeclaredMime: metadata.MIME(), ByteLength: metadata.ByteLength(),
		ChecksumSha256:     checksum,
		InitialLocale:      pgtype.Text{String: string(code), Valid: code != ""},
		InitialAltText:     pgtype.Text{String: initial.Alt(), Valid: code != ""},
		InitialDescription: pgtype.Text{String: description, Valid: hasDescription},
		InitialCaption:     pgtype.Text{String: caption, Valid: hasCaption},
	})
	if errors.Is(err, pgx.ErrNoRows) {
		var absent application.MediaUploadIntent

		return absent, false, nil
	}

	var failure *pgconn.PgError

	if errors.As(err, &failure) && failure.Code == "23514" &&
		failure.ConstraintName == "media_upload_initial_locale_enabled" {
		return application.MediaUploadIntent{}, false, application.ErrInvalidMediaUploadIntent
	}

	if err != nil {
		return application.MediaUploadIntent{}, false,
			fmt.Errorf("insert media upload intent: %w", connectionError{cause: err})
	}

	result, err := decodeMediaUploadIntent(row.ID, row.TemporaryKey, row.CreatedAt, row.ExpiresAt)

	return result, err == nil, err
}

func (transaction *mediaUploadIntentTransaction) ReadMediaUploadIntent(
	ctx context.Context, actor, command identifier.ID,
) (application.MediaUploadIntent, [32]byte, error) {
	row, err := transaction.queries.ReadMediaUploadIntent(ctx, sqlgen.ReadMediaUploadIntentParams{
		ActorID: authorSQLUUID(actor), CommandID: authorSQLUUID(command),
	})
	if err != nil {
		return application.MediaUploadIntent{}, [32]byte{},
			fmt.Errorf("read media upload intent: %w", connectionError{cause: err})
	}

	var hash [32]byte

	if len(row.RequestHash) != len(hash) {
		return application.MediaUploadIntent{}, hash, errMediaUploadIntentStore
	}

	result, err := decodeMediaUploadIntent(row.ID, row.TemporaryKey, row.CreatedAt, row.ExpiresAt)

	return result, [32]byte(row.RequestHash), err
}

func decodeMediaUploadIntent(
	id pgtype.UUID, key string, created, expires pgtype.Timestamptz,
) (application.MediaUploadIntent, error) {
	upload, err := optionalEditorID(id)
	if err != nil {
		return application.MediaUploadIntent{}, errMediaUploadIntentStore
	}

	expectedKey, err := media.TemporaryUploadKey(upload)
	if err != nil || expectedKey != key || !created.Valid || !expires.Valid ||
		expires.Time.Sub(created.Time) != media.UploadLifetime {
		return application.MediaUploadIntent{}, errMediaUploadIntentStore
	}

	return application.MediaUploadIntent{
		ID: upload, TemporaryKey: key, CreatedAt: created.Time, ExpiresAt: expires.Time,
	}, nil
}
