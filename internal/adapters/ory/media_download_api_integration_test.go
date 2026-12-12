//go:build integration && s3integration

package ory_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"io"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/s3"
	"github.com/RevoTale/cms-go/internal/core/identity"
	"github.com/RevoTale/cms-go/internal/core/media"
	"github.com/RevoTale/cms-go/internal/testfixture/rustfs"
)

func TestNativeMediaDownloadGraphQL(t *testing.T) {
	t.Parallel()

	storage := rustfs.Start(t.Context(), t)
	native := startOryFixture(t)
	editor := native.createPasswordIdentity(t)
	fixture, _ := isolateProvisionCMS(t, native)
	actor := insertIsolatedMapping(t, fixture, editor, identity.Editor)
	mediaID, payload := seedNativeDownload(t, fixture, storage, actor)
	address, _, release := fixtureAddresses(t)
	release()

	endpoint, _ := startProvisionAPI(t, fixture, address,
		"CMS_MEDIA_DOWNLOAD_S3_ENDPOINT="+storage.Endpoint,
		"CMS_MEDIA_DOWNLOAD_S3_BUCKET="+rustfs.Bucket, "CMS_MEDIA_DOWNLOAD_S3_REGION="+rustfs.Region,
		"CMS_MEDIA_DOWNLOAD_S3_ACCESS_KEY_ID="+storage.Credentials.AccessKeyID,
		"CMS_MEDIA_DOWNLOAD_S3_SECRET_ACCESS_KEY="+storage.Credentials.SecretAccessKey)
	anonymous := authorCreationHTTP{endpoint: endpoint, token: "", origin: endpoint, cookies: nil}
	query := fmt.Sprintf(`{mediaDownload(selector:{id:%q}){url expiresAt}}`, mediaID)
	started := time.Now()
	grant := readNativeDownload(t, anonymous.reply(t, query))
	require.True(t, grant.ExpiresAt.After(started))
	require.WithinDuration(t, started.Add(time.Minute), grant.ExpiresAt, 2*time.Second)
	assertNativeDownloadPNG(t, storage, grant.URL, payload)
	_, err := fixture.database.admin.Exec(t.Context(), "UPDATE media SET deleted_at=updated_at WHERE id=$1", mediaID)
	require.NoError(t, err)
	require.Contains(t, string(anonymous.reply(t, query).body), `"mediaDownload":null`)
	assertNativeDownloadPNG(t, storage, grant.URL, payload)

	absent := fmt.Sprintf(`{mediaDownload(selector:{id:%q}){url}}`, deleteMediaFixtureCommand)
	require.Contains(t, string(anonymous.reply(t, absent).body), `"mediaDownload":null`)
	malformed := anonymous.reply(t, `{mediaDownload(selector:{id:"bad-id"}){url}}`)
	require.Contains(t, string(malformed.body), `"code":"BAD_REQUEST"`)
}

func seedNativeDownload(t *testing.T, fixture *oryFixture, storage rustfs.Fixture, actor string) (string, []byte) {
	t.Helper()

	var payload bytes.Buffer

	require.NoError(t, png.Encode(&payload, image.NewRGBA(image.Rect(0, 0, 3, 2))))
	blob, err := media.NewBlobIdentity(sha256.Sum256(payload.Bytes()), int64(payload.Len()))
	require.NoError(t, err)
	writer, err := s3.NewBlobWriter(storage.Endpoint, rustfs.Bucket, rustfs.Region,
		s3.StaticUploadCredentials(storage.Credentials.AccessKeyID, storage.Credentials.SecretAccessKey))
	require.NoError(t, err)
	_, err = writer.PutVerifiedBlob(t.Context(), bytes.NewReader(payload.Bytes()), blob, "image/png")
	require.NoError(t, err)

	digest := blob.SHA256()

	var blobID, mediaID string

	err = fixture.database.admin.QueryRow(t.Context(), `INSERT INTO media_blobs
 (id,sha256_digest,byte_length,mime_type,width,height) VALUES(uuidv7(),$1,$2,'image/png',3,2) RETURNING id::text`,
		digest[:], blob.ByteLength()).Scan(&blobID)
	require.NoError(t, err)
	err = fixture.database.admin.QueryRow(t.Context(), `INSERT INTO media(id,blob_id,original_filename,created_by)
 VALUES(uuidv7(),$1,'download.png',$2) RETURNING id::text`, blobID, actor).Scan(&mediaID)
	require.NoError(t, err)

	return mediaID, payload.Bytes()
}

type nativeDownload struct {
	URL       string    `json:"url"`
	ExpiresAt time.Time `json:"expiresAt"`
}

func readNativeDownload(t *testing.T, reply fixtureReply) nativeDownload {
	t.Helper()

	var envelope struct {
		Data struct {
			Grant nativeDownload `json:"mediaDownload"`
		} `json:"data"`
	}

	require.NoError(t, json.Unmarshal(reply.body, &envelope))
	require.NotEmpty(t, envelope.Data.Grant.URL)

	return envelope.Data.Grant
}

func assertNativeDownloadPNG(t *testing.T, storage rustfs.Fixture, target string, want []byte) {
	t.Helper()

	request, err := http.NewRequestWithContext(t.Context(), http.MethodGet, target, http.NoBody)
	require.NoError(t, err)
	reply, err := storage.Client.Do(request)
	require.NoError(t, err)

	defer func() { _ = reply.Body.Close() }()

	require.Equal(t, http.StatusOK, reply.StatusCode)
	got, err := io.ReadAll(io.LimitReader(reply.Body, int64(len(want))+1))
	require.NoError(t, err)
	require.Equal(t, want, got)
}

func assertUnconfiguredMediaDownload(t *testing.T, client authorCreationHTTP, mediaID string) {
	t.Helper()

	query := fmt.Sprintf(`{mediaDownload(selector:{id:%q}){url}}`, mediaID)
	reply := client.reply(t, query)
	require.Contains(t, string(reply.body), `"code":"MEDIA_UNAVAILABLE"`)
	require.NotContains(t, string(reply.body), "X-Amz-Signature")
}
