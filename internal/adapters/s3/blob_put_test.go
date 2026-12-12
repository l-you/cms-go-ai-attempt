package s3_test

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/s3"
	"github.com/RevoTale/cms-go/internal/core/media"
)

func TestConditionalBlobPUTConfirmsStoredBytes(t *testing.T) {
	t.Parallel()

	const document = "staged image bytes"

	digest := sha256.Sum256([]byte(document))
	length := int64(len(document))

	identity, err := media.NewBlobIdentity(digest, length)
	require.NoError(t, err)

	path := "/" + fixtureSignBucket + "/blobs/sha256/" + hex.EncodeToString(digest[:]) + "/" +
		strconv.FormatInt(length, 10)
	checksum := base64.StdEncoding.EncodeToString(digest[:])

	for _, test := range []struct {
		name      string
		putStatus int
		storedSum string
		want      error
	}{
		{"initial put", http.StatusOK, checksum, nil},
		{"replay", http.StatusPreconditionFailed, checksum, nil},
		{"collision", http.StatusPreconditionFailed, "", s3.ErrBlobStorageMismatch},
		{"race", http.StatusConflict, "", s3.ErrBlobStorageUnavailable},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			handler := blobFixtureHandler(t, path, document, checksum, test.putStatus, test.storedSum)
			server := httptest.NewServer(handler)
			t.Cleanup(server.Close)

			writer, err := s3.NewBlobWriter(server.URL, fixtureSignBucket, fixtureSignRegion, uploadTestCredentials())
			require.NoError(t, err)

			stored, err := writer.PutVerifiedBlob(t.Context(), strings.NewReader(document), identity, fixtureUploadMIME)
			if test.want == nil {
				require.NoError(t, err)
				require.Equal(t, digest, stored.Checksum)
				require.True(t, stored.HasChecksum)
				require.Equal(t, length, stored.ByteLength)
				require.Equal(t, "\"persisted-etag\"", stored.ETag)
				require.Equal(t, "stored-version", stored.Version)

				return
			}

			require.ErrorIs(t, err, test.want)
		})
	}
}

func blobFixtureHandler(
	t *testing.T, path, document, checksum string, putStatus int, storedSum string,
) http.Handler {
	t.Helper()

	return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		assert.Equal(t, path, request.URL.Path)

		switch request.Method {
		case http.MethodPut:
			assert.Equal(t, "*", request.Header.Get("If-None-Match"))
			assert.Contains(t, request.Header.Get("Authorization"), "if-none-match")
			assert.Equal(t, checksum, request.Header.Get("X-Amz-Checksum-Sha256"))
			assert.Equal(t, fixtureUploadMIME, request.Header.Get("Content-Type"))
			assert.Equal(t, int64(len(document)), request.ContentLength)

			payload, err := io.ReadAll(request.Body)
			assert.NoError(t, err)
			assert.Equal(t, document, string(payload))
			response.WriteHeader(putStatus)
		case http.MethodHead:
			assert.NotEqual(t, http.StatusConflict, putStatus)
			response.Header().Set("Content-Length", strconv.Itoa(len(document)))
			response.Header().Set("Content-Type", fixtureUploadMIME)
			response.Header().Set("ETag", "\"persisted-etag\"")
			response.Header().Set("X-Amz-Version-Id", "stored-version")
			response.Header().Set("X-Amz-Checksum-Sha256", storedSum)
		default:
			t.Errorf("unexpected method %s", request.Method)
		}
	})
}
