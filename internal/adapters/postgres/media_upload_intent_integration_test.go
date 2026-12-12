//go:build integration

package postgres_test

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"
)

const uploadIntentInsertSQL = `WITH moment AS (SELECT statement_timestamp() AS stamp)
INSERT INTO public.media_uploads
	(id, actor_id, command_id, request_hash, original_filename, declared_mime, byte_length, created_at, expires_at)
SELECT uuidv7(), $1, $2, $3, $4, $5, $6, stamp, stamp + interval '15 minutes' FROM moment
RETURNING id::text, temporary_key, created_at, expires_at`

func TestUploadIntentSchemaStoresBoundedDeclaration(t *testing.T) {
	t.Parallel()

	database := newAcceptanceDatabaseFixture(t)
	ctx := t.Context()
	owner := database.connection
	_, err := owner.Exec(ctx, userFixtureSQL)
	require.NoError(t, err)

	var uploadID, temporaryKey string

	var created, expires time.Time

	digest := make([]byte, 32)
	err = owner.QueryRow(ctx, uploadIntentInsertSQL, acceptanceActorID, acceptanceCommandID, digest,
		"Фото.webp", "image/webp", 20971520).Scan(&uploadID, &temporaryKey, &created, &expires)
	require.NoError(t, err)
	require.Equal(t, "uploads/"+uploadID, temporaryKey)
	require.Equal(t, 15*time.Minute, expires.Sub(created))

	assertUploadIntentSchemaRejectsUnsafeValues(ctx, t, owner, digest)
	assertUploadIntentScope(ctx, t, owner, digest, uploadID)
}

func assertUploadIntentSchemaRejectsUnsafeValues(ctx context.Context, t *testing.T, owner *pgx.Conn, digest []byte) {
	t.Helper()

	for _, input := range []struct {
		name, mime string
		size       int64
	}{
		{"../photo.png", mediaPNG, 1},
		{"a\u0085.png", mediaPNG, 1},
		{"\u00a0", mediaPNG, 1},
		{"photo.svg", "image/svg+xml", 1},
		{"photo.png", mediaPNG, 20971521},
	} {
		err := owner.QueryRow(ctx, uploadIntentInsertSQL, acceptanceActorID, sharedFixtureCommandID(t).String(), digest,
			input.name, input.mime, input.size).Scan(new(string), new(string), new(time.Time), new(time.Time))
		requireJobSQLState(t, err, "23514")
	}
}

func TestUploadIntentSchemaUpgradePreservesExistingMedia(t *testing.T) {
	t.Parallel()

	fixture := newAcceptanceDatabaseFixtureAt(t, acceptanceBeforeMediaUploadIntents)
	owner := fixture.connection
	requireAuthorFixtureSchema(t, owner, "20261113002600")

	ctx := t.Context()
	_, err := owner.Exec(ctx, userFixtureSQL)
	require.NoError(t, err)

	var mediaID string

	err = owner.QueryRow(ctx, `WITH blob AS (
		INSERT INTO public.media_blobs (id, sha256_digest, byte_length, mime_type, width, height)
		VALUES (uuidv7(), decode(repeat('ab', 32), 'hex'), 42, 'image/png', 1, 1) RETURNING id
	)
	INSERT INTO public.media (id, blob_id, original_filename, created_by)
	SELECT uuidv7(), id, 'previous.png', $1 FROM blob RETURNING id::text`, acceptanceActorID).Scan(&mediaID)
	require.NoError(t, err)

	applyAcceptanceMigrations(t, fixture.address, acceptanceNextMigration)
	requireAuthorFixtureSchema(t, owner, "20261113002700")

	var filename string

	err = owner.QueryRow(ctx, "SELECT original_filename FROM public.media WHERE id = $1", mediaID).Scan(&filename)
	require.NoError(t, err)
	require.Equal(t, "previous.png", filename)
}

func assertUploadIntentScope(ctx context.Context, t *testing.T, owner *pgx.Conn, digest []byte, firstID string) {
	t.Helper()

	var otherActor, otherIntent string

	err := owner.QueryRow(ctx, `INSERT INTO public.cms_users (id, ory_identity_id, email, user_role, active)
		VALUES (uuidv7(), gen_random_uuid(), 'another-editor@example.test', 2, true) RETURNING id::text`).
		Scan(&otherActor)
	require.NoError(t, err)
	err = owner.QueryRow(ctx, uploadIntentInsertSQL, otherActor, acceptanceCommandID, digest, "second.webp",
		"image/webp", 7).Scan(&otherIntent, new(string), new(time.Time), new(time.Time))
	require.NoError(t, err)
	require.NotEqual(t, firstID, otherIntent)

	err = owner.QueryRow(ctx, uploadIntentInsertSQL, otherActor, acceptanceCommandID, digest, "second.webp",
		"image/webp", 7).Scan(new(string), new(string), new(time.Time), new(time.Time))
	requireJobSQLState(t, err, "23505")
}
