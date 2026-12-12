package s3_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"fmt"
	"net/url"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/s3"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/media"
)

const (
	fixtureUploadName = "image.png"
	fixtureUploadMIME = "image/png"
	fixtureSignBucket = "test-uploads"
	fixtureSignRegion = "us-east-1"
	fixtureSignOrigin = "https://objects.example.test"
)

func TestUnsignedUploadPayloadBindsDeclaredHeaders(t *testing.T) {
	t.Parallel()

	signer, err := s3.NewUploadSigner(fixtureSignOrigin, fixtureSignBucket, fixtureSignRegion, uploadTestCredentials())
	require.NoError(t, err)

	intent, now := uploadTestIntent(t)
	metadata, err := media.NewUploadMetadata(fixtureUploadName, fixtureUploadMIME, 12, bytes.Repeat([]byte{1}, 32))
	require.NoError(t, err)

	put, err := signer.SignMediaUploadPUT(t.Context(), intent, metadata, now)
	require.NoError(t, err)
	require.Equal(t, intent.ExpiresAt.Truncate(time.Second), put.ExpiresAt)
	require.Equal(t, fixtureUploadMIME, put.ContentType)
	require.Equal(t, "AQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQE=", put.ChecksumSHA256)

	signed, err := url.Parse(put.URL())
	require.NoError(t, err)
	require.Equal(t, "/"+fixtureSignBucket+"/"+intent.TemporaryKey, signed.Path)
	require.Equal(t, "content-length;content-type;host;x-amz-checksum-sha256", signed.Query().Get("X-Amz-SignedHeaders"))
	require.Equal(t, "660", signed.Query().Get("X-Amz-Expires"))
	require.Empty(t, signed.Query().Get("x-amz-checksum-sha256"))
	require.NotContains(t, fmt.Sprintf("%+v %#v", put, put), "X-Amz-Signature")
}

func TestUploadSignerRefusesExpiredOrMismatchedIntent(t *testing.T) {
	t.Parallel()

	signer, err := s3.NewUploadSigner(
		"http://127.0.0.1:9000", fixtureSignBucket, fixtureSignRegion, uploadTestCredentials(),
	)
	require.NoError(t, err)
	intent, now := uploadTestIntent(t)
	metadata, err := media.NewUploadMetadata(fixtureUploadName, fixtureUploadMIME, 12, nil)
	require.NoError(t, err)

	_, err = signer.SignMediaUploadPUT(t.Context(), intent, metadata, intent.ExpiresAt)
	require.ErrorIs(t, err, application.ErrMediaUploadExpired)

	intent.TemporaryKey += "/other"
	_, err = signer.SignMediaUploadPUT(t.Context(), intent, metadata, now)
	require.ErrorIs(t, err, s3.ErrUploadSigningInvalid)
}

func uploadTestIntent(t *testing.T) (application.MediaUploadIntent, time.Time) {
	t.Helper()

	uploadID, err := identifier.Parse("01900000-0000-7000-8000-000000000001")
	require.NoError(t, err)
	key, err := media.TemporaryUploadKey(uploadID)
	require.NoError(t, err)

	created := time.Date(2026, time.November, 18, 12, 0, 0, 600*int(time.Millisecond), time.UTC)

	return application.MediaUploadIntent{
		ID: uploadID, TemporaryKey: key, CreatedAt: created, ExpiresAt: created.Add(media.UploadLifetime),
	}, created.Add(4 * time.Minute)
}

func uploadTestCredentials() aws.CredentialsProviderFunc {
	var credentials aws.Credentials

	credentials.AccessKeyID, credentials.SecretAccessKey = rand.Text(), rand.Text()

	return func(context.Context) (aws.Credentials, error) { return credentials, nil }
}

func TestUploadSignerClampsExpiryToTemporaryCredentials(t *testing.T) {
	t.Parallel()

	intent, now := uploadTestIntent(t)
	credentials, err := uploadTestCredentials().Retrieve(t.Context())
	require.NoError(t, err)

	credentials.CanExpire = true
	credentials.Expires = now.Add(time.Minute)
	credentials.SessionToken = rand.Text()
	provider := aws.CredentialsProviderFunc(func(context.Context) (aws.Credentials, error) {
		return credentials, nil
	})
	signer, err := s3.NewUploadSigner(fixtureSignOrigin, fixtureSignBucket, fixtureSignRegion, provider)
	require.NoError(t, err)
	metadata, err := media.NewUploadMetadata(fixtureUploadName, fixtureUploadMIME, 12, nil)
	require.NoError(t, err)

	put, err := signer.SignMediaUploadPUT(t.Context(), intent, metadata, now)
	require.NoError(t, err)
	require.True(t, credentials.Expires.Truncate(time.Second).Equal(put.ExpiresAt))
	require.Empty(t, put.ChecksumSHA256)

	signed, err := url.Parse(put.URL())
	require.NoError(t, err)
	require.Equal(t, "60", signed.Query().Get("X-Amz-Expires"))
	require.Equal(t, "content-length;content-type;host", signed.Query().Get("X-Amz-SignedHeaders"))

	if credentials.SessionToken != signed.Query().Get("X-Amz-Security-Token") {
		t.Fatal("signed request must carry the temporary credential token")
	}
}
