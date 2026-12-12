//go:build s3integration

package raster_test

import (
	"bytes"
	"crypto/sha256"
	"image"
	"image/png"
	"io"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/raster"
	"github.com/RevoTale/cms-go/internal/adapters/s3"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/media"
	"github.com/RevoTale/cms-go/internal/testfixture/rustfs"
	"github.com/RevoTale/cms-go/internal/worker"
)

func TestValidateStagesAcceptedImageFromRustFS(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	store := rustfs.Start(ctx, t)
	store.EnableVersioning(ctx, t)
	credentials := s3.StaticUploadCredentials(store.Credentials.AccessKeyID, store.Credentials.SecretAccessKey)
	signer, err := s3.NewUploadSigner(store.Endpoint, rustfs.Bucket, rustfs.Region, credentials)
	require.NoError(t, err)

	head, err := s3.NewUploadHeadReader(store.Endpoint, rustfs.Bucket, rustfs.Region, credentials)
	require.NoError(t, err)

	reader, err := s3.NewUploadObjectReader(store.Endpoint, rustfs.Bucket, rustfs.Region, credentials)
	require.NoError(t, err)

	blobs, err := s3.NewBlobWriter(store.Endpoint, rustfs.Bucket, rustfs.Region, credentials)
	require.NoError(t, err)

	var payload bytes.Buffer

	require.NoError(t, png.Encode(&payload, image.NewRGBA(image.Rect(0, 0, 3, 2))))

	digest := sha256.Sum256(payload.Bytes())
	metadata, err := media.NewUploadMetadata("fixture.png", mimePNG, int64(payload.Len()), digest[:])
	require.NoError(t, err)

	intent := rasterUploadIntent(t)
	grant, err := signer.SignMediaUploadPUT(ctx, intent, metadata, intent.CreatedAt)
	require.NoError(t, err)
	putRasterFixture(t, store, grant, &payload)

	observed, err := head.ReadMediaUploadHead(ctx, intent.ID)
	require.NoError(t, err)
	require.True(t, observed.HasChecksum)

	verified, err := worker.StoreVerifiedUpload(ctx, reader, blobs, intent.ID, observed)
	require.NoError(t, err)
	require.Equal(t, digest, verified.Blob.SHA256())
	require.Equal(t, image.Pt(3, 2), verified.Dimensions)

	first := storedRasterVersion(t, store, verified.Blob)
	require.Equal(t, first, verified.Stored.Version)
	require.NotEmpty(t, verified.Stored.ETag)
	require.Equal(t, digest, verified.Stored.Checksum)
	require.True(t, verified.Stored.HasChecksum)
	assertStoredRasterBytes(t, store, verified.Blob)

	replayed, err := worker.StoreVerifiedUpload(ctx, reader, blobs, intent.ID, observed)
	require.NoError(t, err)
	require.Equal(t, verified, replayed)
	require.Equal(t, first, storedRasterVersion(t, store, verified.Blob))
	assertMalformedRasterNotPublished(t, store, signer, head, reader, blobs)
}

func rasterUploadIntent(t *testing.T) application.MediaUploadIntent {
	t.Helper()

	now := time.Now()
	uploadID, err := identifier.NewV7(now)
	require.NoError(t, err)

	key, err := media.TemporaryUploadKey(uploadID)
	require.NoError(t, err)

	return application.MediaUploadIntent{
		ID: uploadID, TemporaryKey: key, CreatedAt: now, ExpiresAt: now.Add(media.UploadLifetime),
	}
}

func putRasterFixture(t *testing.T, store rustfs.Fixture, grant application.MediaUploadPUT, data *bytes.Buffer) {
	t.Helper()

	request, err := http.NewRequestWithContext(t.Context(), http.MethodPut, grant.URL(), data)
	if err != nil {
		t.Fatal("construct image fixture PUT")
	}

	request.Header.Set("Content-Type", grant.ContentType)
	request.Header.Set("X-Amz-Checksum-Sha256", grant.ChecksumSHA256)

	response, err := store.Client.Do(request)
	if err != nil {
		t.Fatal("image fixture PUT failed")
	}

	require.NoError(t, response.Body.Close())
	require.Equal(t, http.StatusOK, response.StatusCode)
}

func storedRasterVersion(t *testing.T, store rustfs.Fixture, blob media.BlobIdentity) string {
	t.Helper()

	response := store.SignedEmptyRequest(t.Context(), t, http.MethodHead, "/"+rustfs.Bucket+"/"+blob.Key())
	require.NoError(t, response.Body.Close())
	require.Equal(t, http.StatusOK, response.StatusCode)

	version := response.Header.Get("X-Amz-Version-Id")
	require.NotEmpty(t, version)

	return version
}

func assertMalformedRasterNotPublished(
	t *testing.T, store rustfs.Fixture, signer *s3.UploadSigner, head *s3.UploadHeadReader,
	reader *s3.UploadObjectReader, blobs *s3.BlobWriter,
) {
	t.Helper()

	intent := rasterUploadIntent(t)
	payload := bytes.NewBufferString("invalid PNG data")
	digest := sha256.Sum256(payload.Bytes())
	blob, err := media.NewBlobIdentity(digest, int64(payload.Len()))
	require.NoError(t, err)

	metadata, err := media.NewUploadMetadata("broken.png", mimePNG, blob.ByteLength(), digest[:])
	require.NoError(t, err)

	grant, err := signer.SignMediaUploadPUT(t.Context(), intent, metadata, intent.CreatedAt)
	require.NoError(t, err)
	putRasterFixture(t, store, grant, payload)

	observed, err := head.ReadMediaUploadHead(t.Context(), intent.ID)
	require.NoError(t, err)

	_, err = worker.StoreVerifiedUpload(t.Context(), reader, blobs, intent.ID, observed)
	require.ErrorIs(t, err, raster.ErrRasterInvalid)

	response := store.SignedEmptyRequest(t.Context(), t, http.MethodHead, "/"+rustfs.Bucket+"/"+blob.Key())
	require.NoError(t, response.Body.Close())
	require.Equal(t, http.StatusNotFound, response.StatusCode)
}

func assertStoredRasterBytes(t *testing.T, store rustfs.Fixture, blob media.BlobIdentity) {
	t.Helper()

	response := store.SignedEmptyRequest(t.Context(), t, http.MethodGet, "/"+rustfs.Bucket+"/"+blob.Key())

	hasher := sha256.New()
	length, err := io.Copy(hasher, response.Body)
	require.NoError(t, response.Body.Close())
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, response.StatusCode)
	require.Equal(t, blob.ByteLength(), length)
	require.Equal(t, blob.SHA256(), [sha256.Size]byte(hasher.Sum(nil)))
}
