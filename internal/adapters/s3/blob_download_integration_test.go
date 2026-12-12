//go:build s3integration

package s3_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"io"
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/s3"
	"github.com/RevoTale/cms-go/internal/core/media"
	"github.com/RevoTale/cms-go/internal/testfixture/rustfs"
)

func TestPrivateBlobDownloadAgainstRustFS(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()

	fixture := rustfs.Start(ctx, t)
	credentials := aws.CredentialsProviderFunc(func(context.Context) (aws.Credentials, error) {
		return fixture.Credentials, nil
	})
	writer, err := s3.NewBlobWriter(fixture.Endpoint, rustfs.Bucket, rustfs.Region, credentials)
	require.NoError(t, err)

	body := []byte("private verified download bytes")
	blob, err := media.NewBlobIdentity(sha256.Sum256(body), int64(len(body)))
	require.NoError(t, err)
	_, err = writer.PutVerifiedBlob(ctx, bytes.NewReader(body), blob, fixtureUploadMIME)
	require.NoError(t, err)
	signer, err := s3.NewBlobDownloadSigner(fixture.Endpoint, rustfs.Bucket, rustfs.Region, credentials)
	require.NoError(t, err)

	now := time.Now()
	grant, err := signer.SignMediaDownloadGET(ctx, blob, now)
	require.NoError(t, err)
	assertNativeDownloadBytes(ctx, t, fixture, grant.URL(), body)
	assertNativeImageCORS(ctx, t, fixture, grant.URL())
	assertNativeDownloadRejected(ctx, t, fixture, http.MethodHead, grant.URL())
	unsigned := fixture.Endpoint + "/" + rustfs.Bucket + "/" + blob.Key()
	assertNativeDownloadRejected(ctx, t, fixture, http.MethodGet, unsigned)
	expired, err := signer.SignMediaDownloadGET(ctx, blob, now.Add(-2*time.Minute))
	require.NoError(t, err)
	assertNativeDownloadRejected(ctx, t, fixture, http.MethodGet, expired.URL())
	changed, err := url.Parse(grant.URL())
	require.NoError(t, err)

	originalQuery := changed.RawQuery
	query := changed.Query()
	query.Set("response-cache-control", "public, max-age=600")
	changed.RawQuery = query.Encode()
	assertNativeDownloadRejected(ctx, t, fixture, http.MethodGet, changed.String())

	changed.RawQuery = originalQuery
	changed.Path += "/other"
	assertNativeDownloadRejected(ctx, t, fixture, http.MethodGet, changed.String())
}

func assertNativeDownloadBytes(ctx context.Context, t *testing.T, fixture rustfs.Fixture, target string, want []byte) {
	t.Helper()

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, target, http.NoBody)
	require.NoError(t, err)
	reply, err := fixture.Client.Do(request)
	require.NoError(t, err)

	defer func() { _ = reply.Body.Close() }()

	require.Equal(t, http.StatusOK, reply.StatusCode)
	require.Equal(t, "private, no-store", reply.Header.Get("Cache-Control"))
	require.Equal(t, fixtureUploadMIME, reply.Header.Get("Content-Type"))
	actual, err := io.ReadAll(io.LimitReader(reply.Body, int64(len(want))+1))
	require.NoError(t, err)
	require.Equal(t, want, actual)
}

func assertNativeDownloadRejected(ctx context.Context, t *testing.T, fixture rustfs.Fixture, method, target string) {
	t.Helper()

	request, err := http.NewRequestWithContext(ctx, method, target, http.NoBody)
	require.NoError(t, err)
	reply, err := fixture.Client.Do(request)
	require.NoError(t, err)
	require.NoError(t, reply.Body.Close())
	require.Equal(t, http.StatusForbidden, reply.StatusCode)
}

func assertNativeImageCORS(ctx context.Context, t *testing.T, fixture rustfs.Fixture, target string) {
	t.Helper()

	for _, scope := range []struct{ origin, allowed string }{
		{rustfs.Origin, rustfs.Origin}, {"https://outside.example.test", ""},
	} {
		request, err := http.NewRequestWithContext(ctx, http.MethodGet, target, http.NoBody)
		require.NoError(t, err)
		request.Header.Set("Origin", scope.origin)
		reply, err := fixture.Client.Do(request)
		require.NoError(t, err)
		require.NoError(t, reply.Body.Close())
		require.Equal(t, scope.allowed, reply.Header.Get("Access-Control-Allow-Origin"))
	}
}
