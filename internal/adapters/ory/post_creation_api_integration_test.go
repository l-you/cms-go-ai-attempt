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

func TestPostCreationNativeGraphQL(t *testing.T) {
	t.Parallel()

	native := startOryFixture(t)
	editor := native.createPasswordIdentity(t)
	session := native.loginNative(t, editor)
	fixture, _ := isolateProvisionCMS(t, native)
	actor := insertIsolatedMapping(t, fixture, editor, identity.Editor)
	endpoint, _ := startProvisionAPIProcess(t, fixture)
	client := authorCreationHTTP{endpoint: endpoint, token: session.token, origin: "", cookies: nil}
	author := createPostFixtureAuthor(t, client, actor)

	operation := nativeCreatePostQuery(authorCreateClientID, author, "native-post")
	created := client.reply(t, operation)
	require.Contains(t, string(created.body), `"__typename":"PostCreated"`)
	assert.Regexp(t, `"globalRevisionId":"[0-9a-f-]{36}"`, string(created.body))
	assert.Regexp(t, `"revisionId":"[0-9a-f-]{36}"`, string(created.body))
	assert.JSONEq(t, string(created.body), string(client.reply(t, operation).body))

	changed := client.reply(t, nativeCreatePostQuery(authorCreateClientID, author, "changed-post"))
	assert.Contains(t, string(changed.body), `"__typename":"CommandConflict"`)

	collision := client.reply(t, nativeCreatePostQuery(authorCreateOtherClientID, author, "native-post"))
	assert.Contains(t, string(collision.body), `"code":"SLUG_TAKEN"`)

	anonymous := authorCreationHTTP{endpoint: endpoint, token: "", origin: fixtureAuthorOrigin, cookies: nil}
	assert.Contains(t, string(anonymous.reply(t, operation).body), `"code":"UNAUTHENTICATED"`)
}

func createPostFixtureAuthor(t *testing.T, client authorCreationHTTP, actor string) string {
	t.Helper()

	reply := client.reply(t, nativeAuthorCreateQuery(actor, authorCreateOtherClientID, "post-author", "Post author"))

	var result struct {
		Data struct {
			CreateAuthor struct {
				AuthorID string `json:"authorId"`
			} `json:"createAuthor"`
		} `json:"data"`
	}

	require.NoError(t, json.Unmarshal(reply.body, &result))
	require.NotEmpty(t, result.Data.CreateAuthor.AuthorID)

	return result.Data.CreateAuthor.AuthorID
}

func nativeCreatePostQuery(command, author, slug string) string {
	return fmt.Sprintf(`mutation {
		createPost(input: { commandId: %q, authorIds: [%q], tagIds: [], locale: EN_US,
			title: "Heading", markdown: "Initial draft", slug: %q }) {
			__typename
			... on PostCreated { postId globalRevisionId revisionId }
			... on PostCreationRejected { code }
		}
	}`, command, author, slug)
}
