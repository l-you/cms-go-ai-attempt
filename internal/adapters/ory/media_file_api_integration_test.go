//go:build integration && s3integration

package ory_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func assertNativeMediaFile(t *testing.T, anonymous, editor authorCreationHTTP, mediaID string) {
	t.Helper()

	query := fmt.Sprintf(`{adminMediaFile(selector:{id:%q,locale:UK_UA}){
  id filename alt contentType width height byteLength}}`, mediaID)
	require.Contains(t, string(anonymous.reply(t, query).body), `"code":"UNAUTHENTICATED"`)
	body := string(editor.reply(t, query).body)
	require.Contains(t, body, fmt.Sprintf(`"id":%q`, mediaID))
	require.Contains(t, body, `"filename":"fixture.png"`)
	require.Contains(t, body, fmt.Sprintf(`"alt":%q`, createMediaTextFixtureAlt))

	untranslated := strings.Replace(query, "UK_UA", "FR_FR", 1)
	require.Contains(t, string(editor.reply(t, untranslated).body), `"alt":null`)

	absent := strings.Replace(query, mediaID, deleteMediaFixtureCommand, 1)
	require.Contains(t, string(editor.reply(t, absent).body), `"adminMediaFile":null`)

	malformed := strings.Replace(query, mediaID, "invalid-uuid", 1)
	require.Contains(t, string(editor.reply(t, malformed).body), `"code":"BAD_REQUEST"`)
}

func assertNativeRemovedMediaFile(t *testing.T, editor authorCreationHTTP, mediaID string) {
	t.Helper()

	query := fmt.Sprintf(`{adminMediaFile(selector:{id:%q,locale:UK_UA}){id filename}}`, mediaID)
	require.Contains(t, string(editor.reply(t, query).body), `"adminMediaFile":null`)
}
