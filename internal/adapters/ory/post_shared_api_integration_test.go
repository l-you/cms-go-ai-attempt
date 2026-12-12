//go:build integration

package ory_test

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/identity"
)

func TestPostSharedDraftNativeGraphQL(t *testing.T) {
	t.Parallel()

	native := startOryFixture(t)
	editor := native.createPasswordIdentity(t)
	session := native.loginNative(t, editor)
	fixture, _ := isolateProvisionCMS(t, native)
	actor := insertIsolatedMapping(t, fixture, editor, identity.Editor)
	endpoint, _ := startProvisionAPIProcess(t, fixture)
	client := authorCreationHTTP{endpoint: endpoint, token: session.token, origin: "", cookies: nil}
	author := createPostFixtureAuthor(t, client, actor)
	reply := client.reply(t, nativeCreatePostQuery(authorCreateClientID, author, "shared-native"))

	var created struct {
		Data struct {
			Post struct {
				ID       string `json:"postId"`
				Revision string `json:"globalRevisionId"`
			} `json:"createPost"`
		} `json:"data"`
	}

	require.NoError(t, json.Unmarshal(reply.body, &created))
	require.NotEmpty(t, created.Data.Post.Revision)

	query := nativeSaveSharedDraft(authorCreateOtherClientID, created.Data.Post.ID, created.Data.Post.Revision, author)
	saved := client.reply(t, query)
	require.Contains(t, string(saved.body), `"__typename":"PostSharedDraftSaved"`)
	assert.Contains(t, string(saved.body), `"version":"2"`)
	assert.JSONEq(t, string(saved.body), string(client.reply(t, query).body))

	stale := client.reply(t,
		nativeSaveSharedDraft(authorCreateClientID, created.Data.Post.ID, created.Data.Post.Revision, author))
	assert.Contains(t, string(stale.body), `"code":"STALE_REVISION"`)
}

func nativeSaveSharedDraft(command, post, expected, author string) string {
	return fmt.Sprintf(`mutation {
		savePostSharedDraft(input: {commandId: %q, postId: %q, expectedRevisionId: %q, authorIds: [%q], tagIds: []}) {
			__typename
			... on PostSharedDraftSaved { postId revisionId version }
			... on PostDraftRejected { code }
		}
	}`, command, post, expected, author)
}
