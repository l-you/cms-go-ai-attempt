package s3_test

import (
	"context"
	"crypto/sha256"
	"fmt"
	"net/url"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/s3"
	"github.com/RevoTale/cms-go/internal/core/media"
)

func TestBlobDownloadSignerBindsOneGET(t *testing.T) {
	t.Parallel()

	signer, err := s3.NewBlobDownloadSigner(
		fixtureSignOrigin, fixtureSignBucket, fixtureSignRegion, uploadTestCredentials())
	require.NoError(t, err)
	blob := downloadTestBlob(t)
	_, now := uploadTestIntent(t)
	grant, err := signer.SignMediaDownloadGET(t.Context(), blob, now)
	require.NoError(t, err)
	signed, err := url.Parse(grant.URL())
	require.NoError(t, err)
	require.Equal(t, fixtureSignOrigin, signed.Scheme+"://"+signed.Host)
	require.Equal(t, "/"+fixtureSignBucket+"/"+blob.Key(), signed.Path)
	require.Equal(t, "60", signed.Query().Get("X-Amz-Expires"))
	require.Equal(t, "host", signed.Query().Get("X-Amz-SignedHeaders"))
	require.Equal(t, "private, no-store", signed.Query().Get("response-cache-control"))
	require.Equal(t, now.UTC().Truncate(time.Second).Add(time.Minute), grant.ExpiresAt)
	require.NotContains(t, fmt.Sprintf("%+v %#v", grant, grant), "X-Amz-Signature")
}

func TestBlobDownloadSignerClampsCredentialDeadline(t *testing.T) {
	t.Parallel()

	_, now := uploadTestIntent(t)
	credentials, err := uploadTestCredentials().Retrieve(t.Context())
	require.NoError(t, err)

	credentials.CanExpire = true
	credentials.Expires = now.Add(20 * time.Second)
	credentials.SessionToken = "download-test-token"
	provider := aws.CredentialsProviderFunc(func(context.Context) (aws.Credentials, error) { return credentials, nil })
	signer, err := s3.NewBlobDownloadSigner(fixtureSignOrigin, fixtureSignBucket, fixtureSignRegion, provider)
	require.NoError(t, err)
	grant, err := signer.SignMediaDownloadGET(t.Context(), downloadTestBlob(t), now)
	require.NoError(t, err)
	require.Equal(t, credentials.Expires.Truncate(time.Second), grant.ExpiresAt)
	signed, err := url.Parse(grant.URL())
	require.NoError(t, err)
	require.Equal(t, "20", signed.Query().Get("X-Amz-Expires"))
	require.Equal(t, credentials.SessionToken, signed.Query().Get("X-Amz-Security-Token"))
	_, err = signer.SignMediaDownloadGET(t.Context(), downloadTestBlob(t), credentials.Expires)
	require.ErrorIs(t, err, s3.ErrDownloadSigningUnavailable)
}

func TestBlobDownloadSignerRefusesInvalidOrCancelledRequest(t *testing.T) {
	t.Parallel()

	signer, err := s3.NewBlobDownloadSigner(
		fixtureSignOrigin, fixtureSignBucket, fixtureSignRegion, uploadTestCredentials())
	require.NoError(t, err)
	_, now := uploadTestIntent(t)

	var invalid media.BlobIdentity

	_, err = signer.SignMediaDownloadGET(t.Context(), invalid, now)
	require.ErrorIs(t, err, s3.ErrDownloadSigningUnavailable)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	_, err = signer.SignMediaDownloadGET(ctx, downloadTestBlob(t), now)
	require.ErrorIs(t, err, s3.ErrDownloadSigningUnavailable)
}

func downloadTestBlob(t *testing.T) media.BlobIdentity {
	t.Helper()

	body := []byte("private verified fixture")
	blob, err := media.NewBlobIdentity(sha256.Sum256(body), int64(len(body)))
	require.NoError(t, err)

	return blob
}
