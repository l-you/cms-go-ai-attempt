//go:build integration

package ory_test

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/identity"
)

func TestPostIndexNativeGraphQL(t *testing.T) {
	t.Parallel()

	native := startOryFixture(t)
	editor := native.createPasswordIdentity(t)
	session := native.loginNative(t, editor)
	fixture, _ := isolateProvisionCMS(t, native)
	actor := insertIsolatedMapping(t, fixture, editor, identity.Editor)
	endpoint, _ := startProvisionAPIProcess(t, fixture)
	client := authorCreationHTTP{endpoint: endpoint, token: session.token, origin: "", cookies: nil}
	author := createPostFixtureAuthor(t, client, actor)

	for _, post := range []struct{ command, slug string }{
		{authorCreateClientID, "index-first"}, {authorCreateOtherClientID, "index-second"},
	} {
		reply := client.reply(t, nativeCreatePostQuery(post.command, author, post.slug))
		require.Contains(t, string(reply.body), `"__typename":"PostCreated"`)
	}

	firstPage := `{ adminPosts(filter: {locale: EN_US, search: "initial"}, first: 1) {
		entries { slug kind published } endCursor hasNextPage } }`
	reply := client.reply(t, firstPage)

	var payload struct {
		Data struct {
			Page struct {
				Cursor string `json:"endCursor"`
				More   bool   `json:"hasNextPage"`
			} `json:"adminPosts"`
		} `json:"data"`
	}

	require.NoError(t, json.Unmarshal(reply.body, &payload))
	require.True(t, payload.Data.Page.More)
	require.NotEmpty(t, payload.Data.Page.Cursor)
	require.Contains(t, string(reply.body), `"slug":"index-second"`)

	query := `{ adminPosts(filter: {locale: EN_US, search: %q}, first: 1, after: %q) {
		entries { slug } hasNextPage } }`
	next := client.reply(t, fmt.Sprintf(query, "initial", payload.Data.Page.Cursor))
	require.JSONEq(t, `{"data":{"adminPosts":{"entries":[{"slug":"index-first"}],"hasNextPage":false}}}`,
		string(next.body))

	cross := client.reply(t, fmt.Sprintf(query, "changed", payload.Data.Page.Cursor))
	require.Contains(t, string(cross.body), `"code":"BAD_REQUEST"`)

	anonymous := authorCreationHTTP{endpoint: endpoint, token: "", origin: fixtureAuthorOrigin, cookies: nil}
	require.Contains(t, string(anonymous.reply(t, firstPage).body), `"code":"UNAUTHENTICATED"`)
}
