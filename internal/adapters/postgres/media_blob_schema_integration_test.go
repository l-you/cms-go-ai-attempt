//go:build integration

package postgres_test

import (
	"encoding/hex"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const mediaBlobInsert = `INSERT INTO public.media_blobs (id, sha256_digest, byte_length, mime_type, width, height)
    VALUES (uuidv7(), $1, $2, $3, $4, $5)`
const mediaRecordInsert = `INSERT INTO public.media (id, blob_id, original_filename, created_by)
    VALUES (uuidv7(), $1, $2, $3)`
const mediaFixtureMaxBytes = 20 * 1024 * 1024
const mediaPNG = "image/png"
const mediaDigest = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

func TestMediaBlobSchemaSharesVerifiedBytesAcrossRecords(t *testing.T) {
	t.Parallel()

	database := newAcceptanceDatabaseFixture(t)
	connection := database.connection
	_, err := connection.Exec(t.Context(), userFixtureSQL)
	require.NoError(t, err)

	var blobID, objectKey string

	err = connection.QueryRow(t.Context(), mediaBlobInsert+" RETURNING id::text, object_key",
		mediaFixtureDigest(t), 512, mediaPNG, 32, 64).Scan(&blobID, &objectKey)
	require.NoError(t, err)
	assert.Equal(t, "blobs/sha256/"+mediaDigest+"/512", objectKey)

	for _, filename := range []string{"avatar.png", "attachment.png"} {
		_, err = connection.Exec(t.Context(), mediaRecordInsert, blobID, filename, acceptanceActorID)
		require.NoError(t, err)
	}

	var count int

	err = connection.QueryRow(t.Context(),
		"SELECT count(DISTINCT id) FROM public.media WHERE blob_id = $1", blobID).Scan(&count)
	require.NoError(t, err)
	assert.Equal(t, 2, count)

	_, err = connection.Exec(t.Context(), "DELETE FROM public.media_blobs WHERE id = $1", blobID)
	requireJobSQLState(t, err, "23001")
}

func TestMediaBlobSchemaRejectsInvalidMetadata(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name   string
		mime   string
		length int64
		width  int32
		height int32
	}{
		{"empty", mediaPNG, 0, 1, 1},
		{"oversized", mediaPNG, mediaFixtureMaxBytes + 1, 1, 1},
		{"SVG", "image/svg+xml", 1, 1, 1},
		{"non-image", "application/pdf", 1, 1, 1},
		{"missing dimension", mediaPNG, 1, 0, 1},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			transaction := localeTransaction(t)
			_, err := transaction.Exec(t.Context(), mediaBlobInsert,
				mediaFixtureDigest(t), test.length, test.mime, test.width, test.height)
			requireJobSQLState(t, err, "23514")
		})
	}
}

func TestMediaBlobSchemaRejectsDuplicateAndShortDigest(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name   string
		digest []byte
		state  string
	}{
		{"duplicate", mediaFixtureDigest(t), "23505"},
		{"short digest", []byte{0}, "23514"},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			transaction := localeTransaction(t)
			_, err := transaction.Exec(t.Context(), mediaBlobInsert,
				mediaFixtureDigest(t), 512, mediaPNG, 32, 64)
			require.NoError(t, err)

			_, err = transaction.Exec(t.Context(), mediaBlobInsert, test.digest, 512, mediaPNG, 32, 64)
			requireJobSQLState(t, err, test.state)
		})
	}
}

func TestMediaBlobSchemaAcceptsExactLimitWithDistinctKey(t *testing.T) {
	t.Parallel()

	transaction := localeTransaction(t)

	var smallKey, largeKey string

	err := transaction.QueryRow(t.Context(), mediaBlobInsert+" RETURNING object_key",
		mediaFixtureDigest(t), 512, mediaPNG, 32, 64).Scan(&smallKey)
	require.NoError(t, err)
	err = transaction.QueryRow(t.Context(), mediaBlobInsert+" RETURNING object_key",
		mediaFixtureDigest(t), mediaFixtureMaxBytes, mediaPNG, 32, 64).Scan(&largeKey)
	require.NoError(t, err)
	assert.Equal(t, "blobs/sha256/"+mediaDigest+"/20971520", largeKey)
	assert.NotEqual(t, smallKey, largeKey)
}

func TestMediaBlobSchemaRejectsUnboundRecord(t *testing.T) {
	t.Parallel()

	transaction := localeTransaction(t)
	_, err := transaction.Exec(t.Context(), userFixtureSQL)
	require.NoError(t, err)

	_, err = transaction.Exec(t.Context(),
		"INSERT INTO public.media (id, blob_id, original_filename, created_by) VALUES (uuidv7(), uuidv7(), $1, $2)",
		"image.png", acceptanceActorID)
	requireJobSQLState(t, err, "23503")
}

func TestMediaBlobSchemaRejectsInvalidRecord(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name     string
		filename string
		creator  string
		state    string
	}{
		{"missing creator", "image.png", "019aa8f1-0000-7000-8000-000000000001", "23503"},
		{"Unix path", "../avatar.png", acceptanceActorID, "23514"},
		{"Windows path", "folder\\avatar.png", acceptanceActorID, "23514"},
		{"empty basename", " ", acceptanceActorID, "23514"},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			transaction := localeTransaction(t)
			_, err := transaction.Exec(t.Context(), userFixtureSQL)
			require.NoError(t, err)

			var blobID string

			err = transaction.QueryRow(t.Context(), mediaBlobInsert+" RETURNING id::text",
				mediaFixtureDigest(t), 512, mediaPNG, 32, 64).Scan(&blobID)
			require.NoError(t, err)
			_, err = transaction.Exec(t.Context(), mediaRecordInsert, blobID, test.filename, test.creator)
			requireJobSQLState(t, err, test.state)
		})
	}
}

func mediaFixtureDigest(t *testing.T) []byte {
	t.Helper()

	digest, err := hex.DecodeString(mediaDigest)
	require.NoError(t, err)

	return digest
}
