//go:build integration

package ory_test

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/identity"
)

type nativePostHistoryPage struct {
	Entries     []nativePostHistoryEntry `json:"entries"`
	EndCursor   *string                  `json:"endCursor"`
	HasNextPage bool                     `json:"hasNextPage"`
}

type nativePostHistoryEntry struct {
	RevisionID     string `json:"revisionId"`
	Sequence       string `json:"sequence"`
	Origin         string `json:"origin"`
	SaveKind       string `json:"saveKind"`
	CurrentDraft   bool   `json:"isCurrentDraft"`
	CurrentPublish bool   `json:"isCurrentPublished"`
}

func TestAdminPostHistoryNativeGraphQL(t *testing.T) {
	t.Parallel()

	native := startOryFixture(t)
	editor := native.createPasswordIdentity(t)
	session := native.loginNative(t, editor)
	fixture, _ := isolateProvisionCMS(t, native)
	actor := insertIsolatedMapping(t, fixture, editor, identity.Editor)
	endpoint, _ := startProvisionAPIProcess(t, fixture)
	client := authorCreationHTTP{endpoint: endpoint, token: session.token, origin: "", cookies: nil}
	post := newNativePublishDraft(t, client, actor, "post-history-native")
	saved := client.reply(t, nativePostDraftQuery(authorCreateOtherClientID, post.ID, post.Revision, "Second draft"))
	require.Contains(t, string(saved.body), `"__typename":"PostDraftSaved"`)

	localized := fmt.Sprintf("{postId:%q,locale:EN_US}", post.ID)
	shared := fmt.Sprintf("{postId:%q}", post.ID)
	query := nativePostHistoryQuery(localized, "first:1")
	assertNativePostHistoryPagination(t, client, post, localized, shared, query)

	anonymous := authorCreationHTTP{endpoint: endpoint, token: "", origin: "", cookies: nil}
	require.Contains(t, string(anonymous.reply(t, query).body), `"code":"UNAUTHENTICATED"`)
	assertNativePostHistorySnapshots(t, client, post, localized, shared)
}

func assertNativePostHistoryPagination(
	t *testing.T, client authorCreationHTTP, post nativePublishDraft, localized, shared, query string,
) {
	t.Helper()

	first := readNativePostHistory(t, client.reply(t, query))
	require.Len(t, first.Entries, 1)
	require.Equal(t, "2", first.Entries[0].Sequence)
	require.Equal(t, "HUMAN", first.Entries[0].Origin)
	require.Equal(t, "MANUAL", first.Entries[0].SaveKind)
	require.True(t, first.Entries[0].CurrentDraft)
	require.False(t, first.Entries[0].CurrentPublish)
	require.True(t, first.HasNextPage)
	require.NotNil(t, first.EndCursor)

	after := fmt.Sprintf("first:1,after:%q", *first.EndCursor)
	second := readNativePostHistory(t, client.reply(t, nativePostHistoryQuery(localized, after)))
	require.Len(t, second.Entries, 1)
	require.Equal(t, post.Revision, second.Entries[0].RevisionID)
	require.False(t, second.HasNextPage)
	require.Contains(t, string(client.reply(t, nativePostHistoryQuery(shared, after)).body), `"code":"BAD_REQUEST"`)

	otherLocale := fmt.Sprintf("{postId:%q,locale:UK_UA}", post.ID)
	rejected := client.reply(t, nativePostHistoryQuery(otherLocale, after))
	require.Contains(t, string(rejected.body), `"code":"BAD_REQUEST"`)
}

func assertNativePostHistorySnapshots(
	t *testing.T, client authorCreationHTTP, post nativePublishDraft, local, shared string,
) {
	t.Helper()

	const snapshot = `{adminPostRevision(selector:{scope:%s,revisionId:%q}){
		revisionId sequence localized{markdown slug} shared{authorIds tagIds}}}`

	localReply := client.reply(t, fmt.Sprintf(snapshot, local, post.Revision))
	require.Contains(t, string(localReply.body), `"markdown":"Initial draft"`)
	require.Contains(t, string(localReply.body), `"shared":null`)
	sharedReply := client.reply(t, fmt.Sprintf(snapshot, shared, post.Shared))
	require.Contains(t, string(sharedReply.body), `"localized":null`)
	require.Contains(t, string(sharedReply.body), `"tagIds":[]`)
	wrongScope := client.reply(t, fmt.Sprintf(snapshot, shared, post.Revision))
	require.JSONEq(t, `{"data":{"adminPostRevision":null}}`, string(wrongScope.body))
}

func nativePostHistoryQuery(scope, pagination string) string {
	return fmt.Sprintf(`{adminPostHistory(scope:%s,%s){
		entries{revisionId sequence origin saveKind isCurrentDraft isCurrentPublished}endCursor hasNextPage}}`,
		scope, pagination)
}

func readNativePostHistory(t *testing.T, reply fixtureReply) nativePostHistoryPage {
	t.Helper()

	var envelope struct {
		Data struct {
			Page nativePostHistoryPage `json:"adminPostHistory"`
		} `json:"data"`
	}

	require.NoError(t, json.Unmarshal(reply.body, &envelope))

	return envelope.Data.Page
}
