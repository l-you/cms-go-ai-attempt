package s3_test

import (
	"crypto/sha256"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/s3"
	"github.com/RevoTale/cms-go/internal/application"
)

const (
	observedETag    = `"accepted-etag"`
	observedVersion = "opaque+/=version"
	observedBytes   = "accepted body"
)

func TestUploadGETSignsAndChecksObservedVersion(t *testing.T) {
	t.Parallel()

	intent, _ := uploadTestIntent(t)
	storage := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		assert.Equal(t, http.MethodGet, request.Method)
		assert.Equal(t, "/"+fixtureSignBucket+"/"+intent.TemporaryKey, request.URL.Path)
		assert.Equal(t, observedVersion, request.URL.Query().Get("versionId"))
		assert.Equal(t, observedETag, request.Header.Get("If-Match"))
		assert.Contains(t, request.Header.Get("Authorization"), "if-match")
		assert.Equal(t, "identity", request.Header.Get("Accept-Encoding"))
		writeObservedObject(t, response, observedVersion, observedETag)
	}))
	t.Cleanup(storage.Close)

	reader, err := s3.NewUploadObjectReader(storage.URL, fixtureSignBucket, fixtureSignRegion, uploadTestCredentials())
	require.NoError(t, err)

	stream, err := reader.OpenMediaUpload(t.Context(), intent.ID, fixtureObservation())
	require.NoError(t, err)

	data, readErr := io.ReadAll(stream)
	require.NoError(t, stream.Close())
	require.NoError(t, readErr)
	require.Equal(t, observedBytes, string(data))
}

func TestUploadGETRejectsChangedObjectAndUnavailableResponses(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		status  int
		version string
		etag    string
		want    error
	}{
		{"changed version", http.StatusOK, "other", observedETag, application.ErrMediaUploadObjectMismatch},
		{"changed ETag", http.StatusOK, observedVersion, `"other"`, application.ErrMediaUploadObjectMismatch},
		{"replacement rejected", http.StatusPreconditionFailed, "", "", application.ErrMediaUploadObjectMismatch},
		{"missing version", http.StatusNotFound, "", "", application.ErrMediaUploadObjectMissing},
		{"redirect", http.StatusTemporaryRedirect, "", "", application.ErrMediaUploadFinalizeUnavailable},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			storage := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, _ *http.Request) {
				if test.status == http.StatusOK {
					writeObservedObject(t, response, test.version, test.etag)

					return
				}

				response.Header().Set("Location", "https://objects.example.test/private")
				response.WriteHeader(test.status)
			}))
			t.Cleanup(storage.Close)

			intent, _ := uploadTestIntent(t)
			reader, err := s3.NewUploadObjectReader(
				storage.URL, fixtureSignBucket, fixtureSignRegion, uploadTestCredentials(),
			)
			require.NoError(t, err)

			stream, err := reader.OpenMediaUpload(t.Context(), intent.ID, fixtureObservation())
			require.ErrorIs(t, err, test.want)
			require.Nil(t, stream)
		})
	}
}

func fixtureObservation() application.MediaUploadObservation {
	return application.MediaUploadObservation{
		ByteLength: int64(len(observedBytes)), ContentType: fixtureUploadMIME,
		Checksum: [sha256.Size]byte{}, HasChecksum: false, ETag: observedETag, Version: observedVersion,
	}
}

func writeObservedObject(t *testing.T, response http.ResponseWriter, version, etag string) {
	t.Helper()

	response.Header().Set("Content-Type", fixtureUploadMIME)
	response.Header().Set("Content-Length", strconv.Itoa(len(observedBytes)))
	response.Header().Set("ETag", etag)
	response.Header().Set("X-Amz-Version-Id", version)

	_, err := io.Copy(response, strings.NewReader(observedBytes))
	assert.NoError(t, err)
}
