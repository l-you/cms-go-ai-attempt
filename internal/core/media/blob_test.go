package media_test

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/media"
)

func TestBlobIdentityMatchesDatabaseKey(t *testing.T) {
	t.Parallel()

	digest := sha256.Sum256([]byte("test blob"))
	length := int64(9)

	blob, err := media.NewBlobIdentity(digest, length)
	require.NoError(t, err)
	require.Equal(t, "blobs/sha256/"+hex.EncodeToString(digest[:])+"/9", blob.Key())
	require.Equal(t, digest, blob.SHA256())
	require.Equal(t, length, blob.ByteLength())
	require.Empty(t, (media.BlobIdentity{}).Key())

	for _, invalid := range []int64{-1, 0, media.MaxUploadBytes + 1} {
		_, err = media.NewBlobIdentity(digest, invalid)
		require.ErrorIs(t, err, media.ErrPayloadLength)
	}
}
