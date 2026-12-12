//go:build integration

package ory_test

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/identity"
)

func TestPostDeleteNativeGraphQLReplaysCommittedReceipt(t *testing.T) {
	t.Parallel()

	native := startOryFixture(t)
	editor := native.createPasswordIdentity(t)
	session := native.loginNative(t, editor)
	fixture, _ := isolateProvisionCMS(t, native)
	actor := insertIsolatedMapping(t, fixture, editor, identity.Editor)
	endpoint, _ := startProvisionAPIProcess(t, fixture)
	client := authorCreationHTTP{endpoint: endpoint, token: session.token, origin: "", cookies: nil}
	anonymous := authorCreationHTTP{endpoint: endpoint, token: "", origin: fixtureAuthorOrigin, cookies: nil}
	post := newNativePublishDraft(t, client, actor, "delete-native")
	selection := fmt.Sprintf("{ adminPostDeletion(selector:{postId:%q}) { postId stateToken } }", post.ID)
	require.Contains(t, string(anonymous.reply(t, selection).body), `"code":"UNAUTHENTICATED"`)

	before := nativePostDeleteToken(t, client, selection, post.ID)
	publish := nativePublishQuery(authorCreateOtherClientID, post, "LOCALE_AND_SHARED")
	require.Contains(t, string(client.reply(t, publish).body), `"__typename":"PostPublished"`)
	current := nativePostDeleteToken(t, client, selection, post.ID)
	require.NotEqual(t, before, current)

	valid := nativePostDeleteCommand(post.ID, current)
	require.Contains(t, string(anonymous.reply(t, valid).body), `"code":"UNAUTHENTICATED"`)

	stale := nativePostDeleteCommand(post.ID, before)
	require.Contains(t, string(client.reply(t, stale).body), `"code":"STALE_REVISION"`)

	receipt := string(client.reply(t, valid).body)
	require.Contains(t, receipt, `"__typename":"PostDeleted"`)
	require.JSONEq(t, receipt, string(client.reply(t, valid).body))
	require.Contains(t, string(client.reply(t, stale).body), `"__typename":"CommandConflict"`)
	require.JSONEq(t, `{"data":{"adminPostDeletion":null}}`, string(client.reply(t, selection).body))

	read := `{publicPostBySlug(slug:"delete-native",locale:EN_US){post{markdown}}}`
	require.JSONEq(t, `{"data":{"publicPostBySlug":null}}`, string(anonymous.reply(t, read).body))
}

func nativePostDeleteToken(t *testing.T, client authorCreationHTTP, selection, postID string) string {
	t.Helper()

	var response struct {
		Data struct {
			Snapshot struct {
				PostID string `json:"postId"`
				Token  string `json:"stateToken"`
			} `json:"adminPostDeletion"`
		} `json:"data"`
	}

	reply := client.reply(t, selection)
	require.NoError(t, json.Unmarshal(reply.body, &response))
	require.Equal(t, postID, response.Data.Snapshot.PostID)
	require.NotEmpty(t, response.Data.Snapshot.Token)

	return response.Data.Snapshot.Token
}

func nativePostDeleteCommand(post, expected string) string {
	return fmt.Sprintf(`mutation {
		deletePost(input:{commandId:%q, postId:%q, expectedState:%q}) {
			__typename
			... on PostDeleted { postId deletedAt }
			... on PostDeleteRejected { code }
			... on CommandConflict { conflictCode: code }
		}
	}`, nativeRestoreCommandID, post, expected)
}
