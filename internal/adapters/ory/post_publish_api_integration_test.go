//go:build integration

package ory_test

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/identity"
)

type nativePublishDraft struct {
	ID       string `json:"postId"`
	Shared   string `json:"globalRevisionId"`
	Revision string `json:"revisionId"`
}

func TestPostPublishNativeGraphQL(t *testing.T) {
	t.Parallel()

	native := startOryFixture(t)
	editor := native.createPasswordIdentity(t)
	session := native.loginNative(t, editor)
	fixture, _ := isolateProvisionCMS(t, native)
	actor := insertIsolatedMapping(t, fixture, editor, identity.Editor)
	endpoint, _ := startProvisionAPIProcess(t, fixture)
	client := authorCreationHTTP{endpoint: endpoint, token: session.token, origin: "", cookies: nil}
	post := newNativePublishDraft(t, client, actor, "publish-native")
	anonymous := authorCreationHTTP{endpoint: endpoint, token: "", origin: fixtureAuthorOrigin, cookies: nil}
	read := `{publicPostBySlug(slug:"publish-native",locale:EN_US){post{slug markdown firstPublishedAt}}}`
	require.JSONEq(t, `{"data":{"publicPostBySlug":null}}`, string(anonymous.reply(t, read).body))

	operation := nativePublishQuery(authorCreateOtherClientID, post, "LOCALE_AND_SHARED")
	require.Contains(t, string(anonymous.reply(t, operation).body), `"code":"UNAUTHENTICATED"`)
	localized := client.reply(t, nativePublishQuery(authorCreateOtherClientID, post, "LOCALE_ONLY"))
	require.Contains(t, string(localized.body), `"code":"SHARED_REVISION_REQUIRED"`)

	first := client.reply(t, operation)
	require.Contains(t, string(first.body), `"__typename":"PostPublished"`)
	require.Contains(t, string(first.body), fmt.Sprintf(`"localeRevisionId":%q`, post.Revision))
	require.JSONEq(t, string(first.body), string(client.reply(t, operation).body))

	conflict := client.reply(t, nativePublishQuery(authorCreateOtherClientID, post, "LOCALE_ONLY"))
	require.Contains(t, string(conflict.body), `"__typename":"CommandConflict"`)
	require.Contains(t, string(anonymous.reply(t, read).body), `"markdown":"Initial draft"`)
}

func newNativePublishDraft(t *testing.T, client authorCreationHTTP, actor, slug string) nativePublishDraft {
	t.Helper()

	author := createPostFixtureAuthor(t, client, actor)

	return readNativePublishDraft(t, client.reply(t, nativeCreatePostQuery(authorCreateClientID, author, slug)))
}

func readNativePublishDraft(t *testing.T, created fixtureReply) nativePublishDraft {
	t.Helper()

	var receipt struct {
		Data struct {
			Post nativePublishDraft `json:"createPost"`
		} `json:"data"`
	}

	require.NoError(t, json.Unmarshal(created.body, &receipt))
	require.NotEmpty(t, receipt.Data.Post.Revision)

	return receipt.Data.Post
}

func nativePublishQuery(command string, post nativePublishDraft, mode string) string {
	return fmt.Sprintf(`mutation {
		publishPost(input:{commandId:%q,postId:%q,locale:EN_US,expectedSharedRevisionId:%q,
			expectedLocaleRevisionId:%q,mode:%s}) {
			__typename
			... on PostPublished { postId locale sharedRevisionId localeRevisionId firstPublishedAt }
			... on PostPublishRejected { code }
			... on CommandConflict { conflictCode: code }
		}
	}`, command, post.ID, post.Shared, post.Revision, mode)
}
