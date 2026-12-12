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

func TestUploadGETAgainstRustFS(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	fixture := rustfs.Start(ctx, t)
	reader, head, signer := nativeUploadReaders(t, fixture)
	intent := newNativeUploadIntent(t)
	original := []byte("accepted object")
	replacement := []byte("replaced object")

	putObservedFixture(ctx, t, fixture, signer, intent, original)

	observed, err := head.ReadMediaUploadHead(ctx, intent.ID)
	require.NoError(t, err)
	require.Empty(t, observed.Version)
	assertNativeUploadBytes(ctx, t, reader, intent.ID, observed, original)
	putObservedFixture(ctx, t, fixture, signer, intent, replacement)

	stream, err := reader.OpenMediaUpload(ctx, intent.ID, observed)
	require.ErrorIs(t, err, application.ErrMediaUploadObjectMismatch)
	require.Nil(t, stream)

	deleted := fixture.SignedEmptyRequest(ctx, t, http.MethodDelete, "/"+rustfs.Bucket+"/"+intent.TemporaryKey)
	require.NoError(t, deleted.Body.Close())
	require.Equal(t, http.StatusNoContent, deleted.StatusCode)

	stream, err = reader.OpenMediaUpload(ctx, intent.ID, observed)
	require.ErrorIs(t, err, application.ErrMediaUploadObjectMissing)
	require.Nil(t, stream)
}

func TestVersionedUploadGETAgainstRustFS(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	fixture := rustfs.Start(ctx, t)
	fixture.EnableVersioning(ctx, t)
	reader, head, signer := nativeUploadReaders(t, fixture)
	intent := newNativeUploadIntent(t)
	original := []byte("accepted version")
	replacement := []byte("replaced version")

	putObservedFixture(ctx, t, fixture, signer, intent, original)

	observed, err := head.ReadMediaUploadHead(ctx, intent.ID)
	require.NoError(t, err)
	require.NotEmpty(t, observed.Version)
	putObservedFixture(ctx, t, fixture, signer, intent, replacement)

	current, err := head.ReadMediaUploadHead(ctx, intent.ID)
	require.NoError(t, err)
	require.NotEqual(t, observed.Version, current.Version)
	assertNativeUploadBytes(ctx, t, reader, intent.ID, observed, original)
}

func nativeUploadReaders(
	t *testing.T, fixture rustfs.Fixture,
) (*s3.UploadObjectReader, *s3.UploadHeadReader, *s3.UploadSigner) {
	t.Helper()

	credentials := aws.CredentialsProviderFunc(func(context.Context) (aws.Credentials, error) {
		return fixture.Credentials, nil
	})
	reader, err := s3.NewUploadObjectReader(fixture.Endpoint, rustfs.Bucket, rustfs.Region, credentials)
	require.NoError(t, err)

	head, err := s3.NewUploadHeadReader(fixture.Endpoint, rustfs.Bucket, rustfs.Region, credentials)
	require.NoError(t, err)

	signer, err := s3.NewUploadSigner(fixture.Endpoint, rustfs.Bucket, rustfs.Region, credentials)
	require.NoError(t, err)

	return reader, head, signer
}

func newNativeUploadIntent(t *testing.T) application.MediaUploadIntent {
	t.Helper()

	intent, _ := uploadTestIntent(t)
	intent.CreatedAt = time.Now()
	intent.ExpiresAt = intent.CreatedAt.Add(media.UploadLifetime)

	return intent
}

func putObservedFixture(
	ctx context.Context, t *testing.T, fixture rustfs.Fixture, signer *s3.UploadSigner,
	intent application.MediaUploadIntent, body []byte,
) {
	t.Helper()

	checksum := sha256.Sum256(body)
	metadata, err := media.NewUploadMetadata(fixtureUploadName, fixtureUploadMIME, int64(len(body)), checksum[:])
	require.NoError(t, err)

	grant, err := signer.SignMediaUploadPUT(ctx, intent, metadata, intent.CreatedAt)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, uploadFixtureBytes(ctx, t, fixture, grant, body, grant.ContentType))
}

func assertNativeUploadBytes(
	ctx context.Context, t *testing.T, reader *s3.UploadObjectReader, upload identifier.ID,
	observed application.MediaUploadObservation, want []byte,
) {
	t.Helper()

	stream, err := reader.OpenMediaUpload(ctx, upload, observed)
	require.NoError(t, err)

	require.True(t, observed.HasChecksum)

	var staged bytes.Buffer

	digest, stageErr := media.StagePayload(stream, &staged, observed.ByteLength, &observed.Checksum)
	require.NoError(t, stream.Close())
	require.NoError(t, stageErr)
	require.Equal(t, sha256.Sum256(want), digest)
	require.Equal(t, want, staged.Bytes())
}
