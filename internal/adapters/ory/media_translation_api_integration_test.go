//go:build integration && s3integration

package ory_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/identity"
)

const mediaWriteSelection = `{kind:__typename
	... on MediaTranslationAccepted {mediaId locale head{revisionId version} unchanged}
	... on MediaTranslationRejected {code}
	... on MediaTranslationInvalid {invalidCode:code}
}`

const (
	editMediaFixtureCommand    = "019bed23-1c20-7000-8000-000000000021"
	restoreMediaFixtureCommand = "019bed23-1c20-7000-8000-000000000022"
	createMediaTextFixtureAlt  = "Початковий підпис"
)

type nativeMediaWriteHead struct {
	Revision string `json:"revisionId"`
	Version  string `json:"version"`
}

func TestNativeMediaTranslationGraphQL(t *testing.T) {
	t.Parallel()

	native := startOryFixture(t)
	editor := native.createPasswordIdentity(t)
	session := native.loginNative(t, editor)
	fixture, _ := isolateProvisionCMS(t, native)
	actor := insertIsolatedMapping(t, fixture, editor, identity.Editor)
	address, _, release := fixtureAddresses(t)
	release()

	endpoint, _ := startProvisionAPI(t, fixture, address)
	client := authorCreationHTTP{endpoint: endpoint, token: session.token, origin: "", cookies: nil}
	anonymous := authorCreationHTTP{endpoint: endpoint, token: "", origin: endpoint, cookies: nil}
	mediaID := seedPublicMedia(t, fixture, actor)
	scope := fmt.Sprintf(`{id:%q,locale:UK_UA}`, mediaID)
	add := fmt.Sprintf(`mutation {write:addMediaLocale(input:{commandId:%q,scope:%s,text:{alt:%q,caption:""}})%s}`,
		authorCreateClientID, scope, createMediaTextFixtureAlt, mediaWriteSelection)
	require.Contains(t, string(anonymous.reply(t, add).body), `"code":"UNAUTHENTICATED"`)

	added := client.reply(t, add)
	first := readMediaWriteHead(t, added)
	require.Equal(t, "1", first.Version)
	assertNativeMediaEditAndRestore(t, fixture, client, mediaID, scope, first)

	require.JSONEq(t, string(added.body), string(client.reply(t, add).body))
	changed := strings.Replace(add, `caption:""`, "caption:null", 1)
	require.Contains(t, string(client.reply(t, changed).body), `"kind":"CommandConflict"`)

	public := fmt.Sprintf(`{publicMedia(input:%s){alt description caption}}`, scope)
	require.Contains(t, string(anonymous.reply(t, public).body), fmt.Sprintf(`"alt":%q`, createMediaTextFixtureAlt))
	require.Contains(t, string(anonymous.reply(t, public).body), `"caption":""`)
	assertNativeMediaLibrary(t, anonymous, client, mediaID)
	assertNativeMediaFile(t, anonymous, client, mediaID)
	assertUnconfiguredMediaDownload(t, anonymous, mediaID)
	assertNativeMediaDeletion(t, fixture, anonymous, client, mediaID, scope)
	assertNativeRemovedMediaFile(t, client, mediaID)
}

func assertNativeMediaEditAndRestore(
	t *testing.T, fixture *oryFixture, client authorCreationHTTP, mediaID, scope string, first nativeMediaWriteHead,
) {
	t.Helper()

	target := nativeMediaWriteTarget(scope, first)
	edit := fmt.Sprintf(`mutation {write:editMediaTranslation(input:{commandId:%q,target:%s,text:{alt:"Новий"}})%s}`,
		editMediaFixtureCommand, target, mediaWriteSelection)
	invalid := strings.Replace(edit, `expectedVersion:"1"`, `expectedVersion:"01"`, 1)
	require.Contains(t, string(client.reply(t, invalid).body), `"kind":"MediaTranslationInvalid"`)

	second := readMediaWriteHead(t, client.reply(t, edit))
	require.Equal(t, "2", second.Version)

	stale := strings.Replace(edit, editMediaFixtureCommand, restoreMediaFixtureCommand, 1)
	require.Contains(t, string(client.reply(t, stale).body), `"code":"STALE_REVISION"`)

	var foreign string

	err := fixture.database.admin.QueryRow(t.Context(), `SELECT id::text FROM public.media_translation_revisions
		WHERE media_id=$1 AND locale='de-DE' AND row_version=1`, mediaID).Scan(&foreign)
	require.NoError(t, err)

	restore := fmt.Sprintf(`mutation {write:restoreMediaTranslation(input:{commandId:%q,
		target:%s,sourceRevisionId:%q})%s}`,
		restoreMediaFixtureCommand, nativeMediaWriteTarget(scope, second), foreign, mediaWriteSelection)
	require.Contains(t, string(client.reply(t, restore).body), `"code":"SOURCE_NOT_FOUND"`)

	accepted := strings.Replace(restore, foreign, first.Revision, 1)
	require.Equal(t, "3", readMediaWriteHead(t, client.reply(t, accepted)).Version)
}

func nativeMediaWriteTarget(scope string, head nativeMediaWriteHead) string {
	return fmt.Sprintf(`{scope:%s,expectedRevisionId:%q,expectedVersion:%q}`, scope, head.Revision, head.Version)
}

func readMediaWriteHead(t *testing.T, reply fixtureReply) nativeMediaWriteHead {
	t.Helper()

	var response struct {
		Data struct {
			Write struct {
				Type string               `json:"kind"`
				Head nativeMediaWriteHead `json:"head"`
			} `json:"write"`
		} `json:"data"`
	}

	require.NoError(t, json.Unmarshal(reply.body, &response))
	require.Equal(t, "MediaTranslationAccepted", response.Data.Write.Type)
	require.NotEmpty(t, response.Data.Write.Head.Revision)

	return response.Data.Write.Head
}
