//go:build integration && s3integration

package ory_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/identity"
	"github.com/RevoTale/cms-go/internal/testfixture/rustfs"
)

const mediaFixturePayload = "owned upload fixture"

func TestNativeMediaUploadGraphQL(t *testing.T) {
	t.Parallel()

	storage := rustfs.Start(t.Context(), t)
	native := startOryFixture(t)
	editor := native.createPasswordIdentity(t)
	session := native.loginNative(t, editor)
	fixture, _ := isolateProvisionCMS(t, native)
	actor := insertIsolatedMapping(t, fixture, editor, identity.Editor)
	address, _, release := fixtureAddresses(t)
	release()

	endpoint, _ := startProvisionAPI(t, fixture, address,
		"CMS_MEDIA_S3_ENDPOINT="+storage.Endpoint, "CMS_MEDIA_S3_BUCKET="+rustfs.Bucket,
		"CMS_MEDIA_S3_REGION="+rustfs.Region, "CMS_MEDIA_S3_ACCESS_KEY_ID="+storage.Credentials.AccessKeyID,
		"CMS_MEDIA_S3_SECRET_ACCESS_KEY="+storage.Credentials.SecretAccessKey)
	client := authorCreationHTTP{endpoint: endpoint, token: session.token, origin: "", cookies: nil}
	anonymous := authorCreationHTTP{endpoint: endpoint, token: "", origin: endpoint, cookies: nil}
	assertNativePublicMedia(t, fixture, anonymous, client, actor)

	create := fmt.Sprintf(`mutation { createMediaUpload(input:{commandId:%q,filename:"fixture.png",
		contentType:"image/png",byteLength:%d,
		initialText:{locale:UK_UA,alt:"Кіт",description:"Опис",caption:""}}) {
		__typename ... on MediaUploadCreated { uploadId putUrl contentType } ... on MediaUploadRejected { code }
	}}`, authorCreateClientID, len(mediaFixturePayload))
	require.Contains(t, string(anonymous.reply(t, create).body), `"code":"UNAUTHENTICATED"`)

	upload := readMediaUploadCreate(t, client.reply(t, create))
	assertNativeUploadStatus(t, client, anonymous, upload.ID, "WAITING_FOR_UPLOAD")
	require.Equal(t, upload.ID, readMediaUploadCreate(t, client.reply(t, create)).ID)
	assertNativeMediaInitialText(t, fixture, upload.ID)

	changed := strings.Replace(create, "Кіт", "Інший кіт", 1)
	require.Contains(t, string(client.reply(t, changed).body), `"__typename":"CommandConflict"`)
	assertMediaLocaleFence(t, fixture, client, create, upload.ID)

	finalize := fmt.Sprintf(`mutation { finalizeMediaUpload(input:{commandId:%q}) {
		__typename ... on MediaUploadFinalized { uploadId jobId } ... on MediaUploadRejected { code }
	}}`, authorCreateClientID)
	require.Contains(t, string(client.reply(t, finalize).body), `"code":"OBJECT_MISSING"`)

	uploadNativeMediaFixture(t, storage, upload)
	accepted := client.reply(t, finalize)
	require.Contains(t, string(accepted.body), `"__typename":"MediaUploadFinalized"`)
	require.Contains(t, string(accepted.body), fmt.Sprintf(`"uploadId":%q`, upload.ID))
	assertNativeUploadStatus(t, client, anonymous, upload.ID, "VERIFYING")
	removeNativeMediaFixture(t, storage, upload.ID)
	require.JSONEq(t, string(accepted.body), string(client.reply(t, finalize).body))
}

type nativeMediaUpload struct {
	ID          string `json:"uploadId"`
	URL         string `json:"putUrl"`
	ContentType string `json:"contentType"`
}

func readMediaUploadCreate(t *testing.T, reply fixtureReply) nativeMediaUpload {
	t.Helper()

	var envelope struct {
		Data struct {
			Upload nativeMediaUpload `json:"createMediaUpload"`
		} `json:"data"`
	}

	require.NoError(t, json.Unmarshal(reply.body, &envelope))
	require.NotEmpty(t, envelope.Data.Upload.ID)
	require.NotEmpty(t, envelope.Data.Upload.URL)

	return envelope.Data.Upload
}

func uploadNativeMediaFixture(t *testing.T, storage rustfs.Fixture, upload nativeMediaUpload) {
	t.Helper()

	request, err := http.NewRequestWithContext(t.Context(), http.MethodPut, upload.URL,
		strings.NewReader(mediaFixturePayload))
	if err != nil {
		t.Fatal("cannot construct native upload")
	}

	request.Header.Set("Content-Type", upload.ContentType)

	response, err := storage.Client.Do(request)
	if err != nil {
		t.Fatal("native upload failed")
	}

	defer func() { _ = response.Body.Close() }()

	require.Equal(t, http.StatusOK, response.StatusCode)
}

func removeNativeMediaFixture(t *testing.T, storage rustfs.Fixture, uploadID string) {
	t.Helper()

	response := storage.SignedEmptyRequest(t.Context(), t, http.MethodDelete, "/"+rustfs.Bucket+"/uploads/"+uploadID)
	defer func() { _ = response.Body.Close() }()

	require.Equal(t, http.StatusNoContent, response.StatusCode)
}

func assertNativeMediaInitialText(t *testing.T, fixture *oryFixture, uploadID string) {
	t.Helper()

	var locale, alt, description, caption string

	err := fixture.database.admin.QueryRow(t.Context(), `SELECT initial_locale, initial_alt_text,
	    initial_description, initial_caption FROM public.media_uploads WHERE id=$1`, uploadID).
		Scan(&locale, &alt, &description, &caption)
	require.NoError(t, err)
	require.Equal(t, "uk-UA", locale)
	require.Equal(t, "Кіт", alt)
	require.Equal(t, "Опис", description)
	require.Empty(t, caption)
}

func assertMediaLocaleFence(t *testing.T, fixture *oryFixture, client authorCreationHTTP, create, uploadID string) {
	t.Helper()

	changed := strings.Replace(create, "UK_UA", "EN_US", 1)
	require.Contains(t, string(client.reply(t, changed).body), `"__typename":"CommandConflict"`)

	_, err := fixture.database.admin.Exec(t.Context(), "UPDATE public.locales SET enabled=false WHERE code='uk-UA'")
	require.NoError(t, err)
	require.Equal(t, uploadID, readMediaUploadCreate(t, client.reply(t, create)).ID)

	const anotherCommand = "f5bb485f-b4e4-4f4b-a4f5-fbd9cbecbcbb"

	newUpload := strings.Replace(create, authorCreateClientID, anotherCommand, 1)
	require.Contains(t, string(client.reply(t, newUpload).body), `"code":"INVALID_INPUT"`)
}

func assertNativeUploadStatus(
	t *testing.T, editor, anonymous authorCreationHTTP, uploadID, phase string,
) {
	t.Helper()

	query := fmt.Sprintf(`{mediaUploadStatus(uploadId:%q){uploadId state jobId mediaId expiresAt}}`, uploadID)
	require.Contains(t, string(anonymous.reply(t, query).body), `"code":"UNAUTHENTICATED"`)
	response := editor.reply(t, query)
	require.Contains(t, string(response.body), fmt.Sprintf(`"state":%q`, phase))
	require.Contains(t, string(response.body), fmt.Sprintf(`"uploadId":%q`, uploadID))
	require.NotContains(t, string(response.body), "uploads/")
}
