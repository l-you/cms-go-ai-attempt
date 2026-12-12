//go:build integration

package ory_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/identity"
)

func TestPostWideUnpublishNativeGraphQLReplaysAfterRepublication(t *testing.T) {
	t.Parallel()

	native := startOryFixture(t)
	editor := native.createPasswordIdentity(t)
	session := native.loginNative(t, editor)
	fixture, _ := isolateProvisionCMS(t, native)
	actor := insertIsolatedMapping(t, fixture, editor, identity.Editor)
	endpoint, _ := startProvisionAPIProcess(t, fixture)
	client := authorCreationHTTP{endpoint: endpoint, token: session.token, origin: "", cookies: nil}
	anonymous := authorCreationHTTP{endpoint: endpoint, token: "", origin: fixtureAuthorOrigin, cookies: nil}
	post := newNativePublishDraft(t, client, actor, "whole-post-native")
	first := nativePublishQuery(authorCreateOtherClientID, post, "LOCALE_AND_SHARED")
	require.Contains(t, string(client.reply(t, first).body), `"__typename":"PostPublished"`)

	publication := nativePostPublicationQuery(post.ID)
	assertNativeWholePostPublication(t, client, publication, post)
	require.Contains(t, string(anonymous.reply(t, publication).body), `"code":"UNAUTHENTICATED"`)

	mutation := nativeWideUnpublishQuery(post)
	require.Contains(t, string(anonymous.reply(t, mutation).body), `"code":"UNAUTHENTICATED"`)

	mismatched := post
	mismatched.Revision = post.Shared
	stale := nativeWideUnpublishQuery(mismatched)
	require.Contains(t, string(client.reply(t, stale).body), `"code":"STALE_REVISION"`)

	receipt := string(client.reply(t, mutation).body)
	require.Contains(t, receipt, `"__typename":"PostWideUnpublished"`)
	require.Contains(t, receipt, fmt.Sprintf(`"localeRevisionId":%q`, post.Revision))

	read := `{publicPostBySlug(slug:"whole-post-native",locale:EN_US){post{markdown}}}`
	require.JSONEq(t, `{"data":{"publicPostBySlug":null}}`, string(anonymous.reply(t, read).body))
	require.JSONEq(t, `{"data":{"adminPostPublication":null}}`, string(client.reply(t, publication).body))

	republish := nativePublishQuery("880052ae-d32c-4b56-b82d-0dc711080917", post, "LOCALE_ONLY")
	require.Contains(t, string(client.reply(t, republish).body), `"__typename":"PostPublished"`)
	require.JSONEq(t, receipt, string(client.reply(t, mutation).body))
	require.Contains(t, string(anonymous.reply(t, read).body), `"markdown":"Initial draft"`)
	require.Contains(t, string(client.reply(t, stale).body), `"__typename":"CommandConflict"`)
}

func nativeWideUnpublishQuery(post nativePublishDraft) string {
	return fmt.Sprintf(`mutation {
		unpublishAllPostLocales(input:{commandId:%q, postId:%q, expectedSharedRevisionId:%q,
			expectedLocales:[{locale:EN_US, localeRevisionId:%q}]}) {
			__typename
			... on PostWideUnpublished { postId sharedRevisionId locales { locale localeRevisionId } firstPublishedAt }
			... on PostUnpublishRejected { code }
			... on CommandConflict { conflictCode: code }
		}
	}`, nativeRestoreCommandID, post.ID, post.Shared, post.Revision)
}

func nativePostPublicationQuery(post string) string {
	return fmt.Sprintf(`{ adminPostPublication(selector:{postId:%q}) {
		postId sharedRevisionId locales { locale localeRevisionId enabled }
	} }`, post)
}

func assertNativeWholePostPublication(t *testing.T, client authorCreationHTTP, query string, post nativePublishDraft) {
	t.Helper()

	expected := fmt.Sprintf(`{"data":{"adminPostPublication":{"postId":%q,"sharedRevisionId":%q,
		"locales":[{"locale":"EN_US","localeRevisionId":%q,"enabled":true}]}}}`, post.ID, post.Shared, post.Revision)
	require.JSONEq(t, expected, string(client.reply(t, query).body))
}
