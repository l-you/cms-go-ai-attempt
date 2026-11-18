package media_test

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/media"
)

const (
	pngName = "a.png"
	pngMIME = "image/png"
)

func TestUploadMetadataPreservesDisplayNameAndCopiesChecksum(t *testing.T) {
	t.Parallel()

	digest := bytes.Repeat([]byte{0xa5}, 32)
	metadata, err := media.NewUploadMetadata("  Фото 📷.webp  ", "image/webp", media.MaxUploadBytes, digest)
	require.NoError(t, err)

	digest[0] = 0

	require.Equal(t, "  Фото 📷.webp  ", metadata.Filename())
	require.Equal(t, "image/webp", metadata.MIME())
	require.EqualValues(t, media.MaxUploadBytes, metadata.ByteLength())
	actual, present := metadata.SHA256()
	require.True(t, present)
	require.Equal(t, bytes.Repeat([]byte{0xa5}, 32), actual[:])
}

func TestUploadMetadataRejectsInvalidClientValues(t *testing.T) {
	t.Parallel()

	for _, name := range []string{"", "  ", ".", "..", "a/b.png", `a\b.png`, "x\u0085.png", "\xff",
		string(bytes.Repeat([]byte("x"), 256))} {
		_, err := media.NewUploadMetadata(name, pngMIME, 1, nil)
		require.ErrorIs(t, err, media.ErrUploadFilename)
	}

	for _, mime := range []string{"text/plain", "image/", "image/*", "Image/PNG", "image/png; charset=utf-8",
		"image/svg+xml", "image/svg"} {
		_, err := media.NewUploadMetadata(pngName, mime, 1, nil)
		require.ErrorIs(t, err, media.ErrUploadMIME)
	}

	for _, length := range []int64{-1, 0, media.MaxUploadBytes + 1} {
		_, err := media.NewUploadMetadata(pngName, pngMIME, length, nil)
		require.ErrorIs(t, err, media.ErrUploadSize)
	}

	for _, checksum := range [][]byte{{}, make([]byte, 31), make([]byte, 33)} {
		_, err := media.NewUploadMetadata(pngName, pngMIME, 1, checksum)
		require.ErrorIs(t, err, media.ErrUploadChecksum)
	}
}

func TestUploadFingerprintBindsEveryField(t *testing.T) {
	t.Parallel()

	base, err := media.NewUploadMetadata(pngName, pngMIME, 1, nil)
	require.NoError(t, err)

	for _, variant := range []struct {
		filename string
		mime     string
		length   int64
		checksum []byte
	}{
		{"b.png", pngMIME, 1, nil},
		{pngName, "image/webp", 1, nil},
		{pngName, pngMIME, 2, nil},
		{pngName, pngMIME, 1, make([]byte, 32)},
	} {
		changed, err := media.NewUploadMetadata(variant.filename, variant.mime, variant.length, variant.checksum)
		require.NoError(t, err)
		require.NotEqual(t, base.Fingerprint(), changed.Fingerprint())
	}

	retry, err := media.NewUploadMetadata(pngName, pngMIME, 1, nil)
	require.NoError(t, err)
	require.Equal(t, base.Fingerprint(), retry.Fingerprint())
}

func TestUploadTemporaryKeyRequiresInternalID(t *testing.T) {
	t.Parallel()

	id, err := identifier.Parse("01900000-0000-7000-8000-000000000001")
	require.NoError(t, err)
	key, err := media.TemporaryUploadKey(id)
	require.NoError(t, err)
	require.Equal(t, "uploads/01900000-0000-7000-8000-000000000001", key)

	foreign, err := identifier.Parse("01900000-0000-4000-8000-000000000001")
	require.NoError(t, err)
	_, err = media.TemporaryUploadKey(foreign)
	require.ErrorIs(t, err, media.ErrUploadID)
}
