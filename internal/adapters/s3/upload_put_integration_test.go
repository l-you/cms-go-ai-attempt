//go:build s3integration

package s3_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"net/http"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/s3"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/media"
	"github.com/RevoTale/cms-go/internal/testfixture/rustfs"
)

func TestUploadPUTAgainstRustFS(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()

	fixture := rustfs.Start(ctx, t)
	signer, err := s3.NewUploadSigner(fixture.Endpoint, rustfs.Bucket, rustfs.Region,
		aws.CredentialsProviderFunc(func(context.Context) (aws.Credentials, error) {
			return fixture.Credentials, nil
		}))
	require.NoError(t, err)

	body := []byte("owned-fixture")
	checksum := sha256.Sum256(body)
	metadata, err := media.NewUploadMetadata("example.png", "image/png", int64(len(body)), checksum[:])
	require.NoError(t, err)

	intent, _ := uploadTestIntent(t)
	intent.CreatedAt = time.Now()
	intent.ExpiresAt = intent.CreatedAt.Add(media.UploadLifetime)

	put, err := signer.SignMediaUploadPUT(ctx, intent, metadata, intent.CreatedAt)
	require.NoError(t, err)

	assertRustFSRejectsMismatchedUpload(ctx, t, fixture, put, body)
	assertRustFSUploadPreflight(ctx, t, fixture, put)
	require.Equal(t, http.StatusOK, uploadFixtureBytes(ctx, t, fixture, put, body, put.ContentType))

	head := fixture.SignedEmptyRequest(ctx, t, http.MethodHead, "/"+rustfs.Bucket+"/"+intent.TemporaryKey)
	defer func() { _ = head.Body.Close() }()

	require.Equal(t, http.StatusOK, head.StatusCode)
	require.Equal(t, int64(len(body)), head.ContentLength)
	require.Equal(t, put.ContentType, head.Header.Get("Content-Type"))
	require.Equal(t, put.ChecksumSHA256, head.Header.Get("X-Amz-Checksum-Sha256"))
	assertRuntimeUploadHead(ctx, t, fixture, intent, checksum)

	intent.CreatedAt = intent.CreatedAt.Add(-media.UploadLifetime - time.Minute)
	intent.ExpiresAt = intent.CreatedAt.Add(media.UploadLifetime)
	expired, err := signer.SignMediaUploadPUT(ctx, intent, metadata, intent.CreatedAt)
	require.NoError(t, err)
	require.Equal(t, http.StatusForbidden, uploadFixtureBytes(ctx, t, fixture, expired, body, expired.ContentType))
}

func assertRustFSRejectsMismatchedUpload(
	ctx context.Context, t *testing.T, fixture rustfs.Fixture, put application.MediaUploadPUT, body []byte,
) {
	t.Helper()

	require.Equal(t, http.StatusForbidden, uploadFixtureBytes(ctx, t, fixture, put, body, "image/jpeg"))
	require.Equal(t, http.StatusForbidden, uploadFixtureBytes(ctx, t, fixture, put, body[:1], put.ContentType))

	wrong := bytes.Repeat([]byte{42}, len(body))
	require.Equal(t, http.StatusBadRequest, uploadFixtureBytes(ctx, t, fixture, put, wrong, put.ContentType))
}

func uploadFixtureBytes(
	ctx context.Context, t *testing.T, fixture rustfs.Fixture, put application.MediaUploadPUT,
	body []byte, contentType string,
) int {
	t.Helper()

	request, err := http.NewRequestWithContext(ctx, http.MethodPut, put.URL(), bytes.NewReader(body))
	if err != nil {
		t.Fatal("cannot construct fixture request")
	}

	request.Header.Set("Content-Type", contentType)
	request.Header.Set("X-Amz-Checksum-Sha256", put.ChecksumSHA256)

	response, err := fixture.Client.Do(request)
	if err != nil {
		t.Fatal("fixture PUT transport failed")
	}

	defer func() { _ = response.Body.Close() }()

	return response.StatusCode
}

func assertRustFSUploadPreflight(
	ctx context.Context, t *testing.T, fixture rustfs.Fixture, put application.MediaUploadPUT,
) {
	t.Helper()

	allowed := fixturePreflight(ctx, t, fixture, put, rustfs.Origin)
	defer func() { _ = allowed.Body.Close() }()

	require.Equal(t, http.StatusOK, allowed.StatusCode)
	require.Equal(t, rustfs.Origin, allowed.Header.Get("Access-Control-Allow-Origin"))
	require.Contains(t, allowed.Header.Get("Access-Control-Allow-Methods"), "PUT")

	rejected := fixturePreflight(ctx, t, fixture, put, "https://outside.example.test")
	defer func() { _ = rejected.Body.Close() }()

	require.Empty(t, rejected.Header.Get("Access-Control-Allow-Origin"))
}

func fixturePreflight(
	ctx context.Context, t *testing.T, fixture rustfs.Fixture, put application.MediaUploadPUT, origin string,
) *http.Response {
	t.Helper()

	request, err := http.NewRequestWithContext(ctx, http.MethodOptions, put.URL(), http.NoBody)
	if err != nil {
		t.Fatal("cannot construct CORS preflight")
	}

	request.Header.Set("Origin", origin)
	request.Header.Set("Access-Control-Request-Method", http.MethodPut)
	request.Header.Set("Access-Control-Request-Headers", "content-type,x-amz-checksum-sha256")

	response, err := fixture.Client.Do(request)
	if err != nil {
		t.Fatal("CORS preflight failed")
	}

	return response
}

func assertRuntimeUploadHead(
	ctx context.Context, t *testing.T, fixture rustfs.Fixture, intent application.MediaUploadIntent, checksum [32]byte,
) {
	t.Helper()

	reader, err := s3.NewUploadHeadReader(fixture.Endpoint, rustfs.Bucket, rustfs.Region,
		aws.CredentialsProviderFunc(func(context.Context) (aws.Credentials, error) {
			return fixture.Credentials, nil
		}))
	require.NoError(t, err)
	observed, err := reader.ReadMediaUploadHead(ctx, intent.ID)
	require.NoError(t, err)
	require.True(t, observed.HasChecksum)
	require.Equal(t, checksum, observed.Checksum)
	require.Equal(t, fixtureUploadMIME, observed.ContentType)
	require.NotEmpty(t, observed.ETag)

	missing, err := identifier.NewV7(time.Now())
	require.NoError(t, err)
	_, err = reader.ReadMediaUploadHead(ctx, missing)
	require.ErrorIs(t, err, application.ErrMediaUploadObjectMissing)
}
