//go:build integration

package ory_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/identity"
)

func TestPostUnpublishNativeGraphQLReplaysAfterRepublication(t *testing.T) {
	t.Parallel()

	native := startOryFixture(t)
	editor := native.createPasswordIdentity(t)
	session := native.loginNative(t, editor)
	fixture, _ := isolateProvisionCMS(t, native)
	actor := insertIsolatedMapping(t, fixture, editor, identity.Editor)
	endpoint, _ := startProvisionAPIProcess(t, fixture)
	client := authorCreationHTTP{endpoint: endpoint, token: session.token, origin: "", cookies: nil}
	anonymous := authorCreationHTTP{endpoint: endpoint, token: "", origin: fixtureAuthorOrigin, cookies: nil}
	post := newNativePublishDraft(t, client, actor, "unpublish-native")
	first := nativePublishQuery(authorCreateOtherClientID, post, "LOCALE_AND_SHARED")
	require.Contains(t, string(client.reply(t, first).body), `"__typename":"PostPublished"`)

	mutation := nativeUnpublishQuery(nativeRestoreCommandID, post, "EN_US")
	require.Contains(t, string(anonymous.reply(t, mutation).body), `"code":"UNAUTHENTICATED"`)

	mismatched := post
	mismatched.Revision = post.Shared
	stale := nativeUnpublishQuery(nativeRestoreCommandID, mismatched, "EN_US")
	require.Contains(t, string(client.reply(t, stale).body), `"code":"STALE_REVISION"`)

	receipt := string(client.reply(t, mutation).body)
	require.Contains(t, receipt, `"__typename":"PostUnpublished"`)
	require.Contains(t, receipt, fmt.Sprintf(`"localeRevisionId":%q`, post.Revision))

	read := `{publicPostBySlug(slug:"unpublish-native",locale:EN_US){post{markdown}}}`
	require.JSONEq(t, `{"data":{"publicPostBySlug":null}}`, string(anonymous.reply(t, read).body))

	republish := nativePublishQuery("880052ae-d32c-4b56-b82d-0dc711080917", post, "LOCALE_ONLY")
	require.Contains(t, string(client.reply(t, republish).body), `"__typename":"PostPublished"`)
	require.JSONEq(t, receipt, string(client.reply(t, mutation).body))
	require.Contains(t, string(anonymous.reply(t, read).body), `"markdown":"Initial draft"`)
	require.Contains(t, string(client.reply(t, stale).body), `"__typename":"CommandConflict"`)
}

func nativeUnpublishQuery(command string, post nativePublishDraft, code string) string {
	return fmt.Sprintf(`mutation {
		unpublishPost(input:{commandId:%q,postId:%q,locale:%s,expectedSharedRevisionId:%q,
			expectedLocaleRevisionId:%q}) {
			__typename
			... on PostUnpublished { postId locale sharedRevisionId localeRevisionId firstPublishedAt }
			... on PostUnpublishRejected { code }
			... on CommandConflict { conflictCode: code }
		}
	}`, command, post.ID, code, post.Shared, post.Revision)
}
