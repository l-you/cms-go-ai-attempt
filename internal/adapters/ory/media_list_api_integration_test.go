//go:build integration && s3integration

package ory_test

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

func assertNativeMediaLibrary(t *testing.T, anonymous, editor authorCreationHTTP, mediaID string) {
	t.Helper()

	const query = `{adminMedia(locale:UK_UA,first:1){
		entries{id filename alt contentType width height byteLength} endCursor hasNextPage}}`

	require.Contains(t, string(anonymous.reply(t, query).body), `"code":"UNAUTHENTICATED"`)
	reply := editor.reply(t, query)
	require.Contains(t, string(reply.body), fmt.Sprintf(`"id":%q`, mediaID))
	require.Contains(t, string(reply.body), fmt.Sprintf(`"alt":%q`, createMediaTextFixtureAlt))
	require.Contains(t, string(reply.body), `"filename":"fixture.png"`)

	var page struct {
		Data struct {
			Media struct {
				Cursor string `json:"endCursor"`
			} `json:"adminMedia"`
		} `json:"data"`
	}

	require.NoError(t, json.Unmarshal(reply.body, &page))
	require.NotEmpty(t, page.Data.Media.Cursor)

	crossLocale := fmt.Sprintf(`{adminMedia(locale:FR_FR,first:1,after:%q){endCursor}}`, page.Data.Media.Cursor)
	require.Contains(t, string(editor.reply(t, crossLocale).body), `"code":"BAD_REQUEST"`)

	missingLocale := `{adminMedia(locale:FR_FR,first:1){entries{alt}}}`
	require.Contains(t, string(editor.reply(t, missingLocale).body), `"alt":null`)
}
