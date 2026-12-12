//go:build s3integration

package raster_test

import (
	"bytes"
	"crypto/sha256"
	"image"
	"image/gif"
	"io"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/s3"
	"github.com/RevoTale/cms-go/internal/core/media"
	"github.com/RevoTale/cms-go/internal/testfixture/rustfs"
	"github.com/RevoTale/cms-go/internal/worker"
)

func TestAnimatedGIFIsVerifiedAndStoredUnchanged(t *testing.T) {
	t.Parallel()

	store := rustfs.Start(t.Context(), t)
	body := encodedGIF(t, image.Pt(3, 2), image.Rect(0, 0, 3, 2), 2)
	verified := storeGIFPayload(t, store, body)
	require.Equal(t, image.Pt(3, 2), verified.Dimensions)
	require.Equal(t, sha256.Sum256(body), verified.Blob.SHA256())

	reply := store.SignedEmptyRequest(t.Context(), t, http.MethodGet, "/"+rustfs.Bucket+"/"+verified.Blob.Key())

	defer func() { _ = reply.Body.Close() }()

	require.Equal(t, http.StatusOK, reply.StatusCode)
	require.Equal(t, mimeGIF, reply.Header.Get("Content-Type"))
	stored, err := io.ReadAll(io.LimitReader(reply.Body, int64(len(body))+1))
	require.NoError(t, err)
	require.Equal(t, body, stored)
	decoded, err := gif.DecodeAll(bytes.NewReader(stored))
	require.NoError(t, err)
	require.Len(t, decoded.Image, 2)
}

func storeGIFPayload(t *testing.T, store rustfs.Fixture, body []byte) worker.VerifiedUpload {
	t.Helper()

	credentials := s3.StaticUploadCredentials(store.Credentials.AccessKeyID, store.Credentials.SecretAccessKey)
	signer, err := s3.NewUploadSigner(store.Endpoint, rustfs.Bucket, rustfs.Region, credentials)
	require.NoError(t, err)

	head, err := s3.NewUploadHeadReader(store.Endpoint, rustfs.Bucket, rustfs.Region, credentials)
	require.NoError(t, err)

	reader, err := s3.NewUploadObjectReader(store.Endpoint, rustfs.Bucket, rustfs.Region, credentials)
	require.NoError(t, err)

	blobs, err := s3.NewBlobWriter(store.Endpoint, rustfs.Bucket, rustfs.Region, credentials)
	require.NoError(t, err)

	digest := sha256.Sum256(body)
	metadata, err := media.NewUploadMetadata("animation.gif", mimeGIF, int64(len(body)), digest[:])
	require.NoError(t, err)

	intent := rasterUploadIntent(t)
	grant, err := signer.SignMediaUploadPUT(t.Context(), intent, metadata, intent.CreatedAt)
	require.NoError(t, err)
	putRasterFixture(t, store, grant, bytes.NewBuffer(body))

	observed, err := head.ReadMediaUploadHead(t.Context(), intent.ID)
	require.NoError(t, err)

	verified, err := worker.StoreVerifiedUpload(t.Context(), reader, blobs, intent.ID, observed)
	require.NoError(t, err)

	return verified
}
