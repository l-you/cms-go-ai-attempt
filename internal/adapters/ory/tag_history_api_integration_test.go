//go:build integration

package ory_test

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/identity"
)

type nativeTagHistoryEntry struct {
	Head struct {
		RevisionID string `json:"revisionId"`
		Version    string `json:"version"`
	} `json:"head"`
	Action    string `json:"action"`
	CreatedAt string `json:"createdAt"`
}

type nativeTagHistoryPage struct {
	Entries     []nativeTagHistoryEntry `json:"entries"`
	EndCursor   *string                 `json:"endCursor"`
	HasNextPage bool                    `json:"hasNextPage"`
}

func TestAdminTagHistoryNativeGraphQL(t *testing.T) {
	t.Parallel()

	native := startOryFixture(t)
	editor := native.createPasswordIdentity(t)
	session := native.loginNative(t, editor)
	fixture, _ := isolateProvisionCMS(t, native)
	actor := insertIsolatedMapping(t, fixture, editor, identity.Editor)
	endpoint, _ := startProvisionAPIProcess(t, fixture)
	request := authorCreationHTTP{endpoint: endpoint, token: session.token, origin: "", cookies: nil}
	created := readNativeTagReceipt(t, request.reply(t, nativeCreateTagQuery(authorCreateClientID, "History", "Initial")))
	edited := readNativeTagWrite(t, request.reply(t,
		nativeEditTagIdentifier(created, authorCreateOtherClientID, "Edited")))
	shared := fmt.Sprintf("{id:%q}", created.TagID)
	localized := fmt.Sprintf("{id:%q,locale:EN_US}", created.TagID)
	first := readNativeTagHistory(t, request.reply(t, nativeTagHistoryQuery(shared, "first:1")))
	require.Len(t, first.Entries, 1)
	assert.Equal(t, edited.Head.RevisionID, first.Entries[0].Head.RevisionID)
	assert.Equal(t, "UPDATE", first.Entries[0].Action)
	require.NotNil(t, first.EndCursor)
	assert.True(t, first.HasNextPage)
	assertTagHistoryCursor(t, request, created, first)
	after := fmt.Sprintf("first:1,after:%q", *first.EndCursor)
	last := readNativeTagHistory(t, request.reply(t, nativeTagHistoryQuery(shared, after)))
	require.Len(t, last.Entries, 1)
	assert.Equal(t, created.GlobalRevisionID, last.Entries[0].Head.RevisionID)
	assert.Equal(t, "CREATE", last.Entries[0].Action)
	assert.False(t, last.HasNextPage)

	local := readNativeTagHistory(t, request.reply(t, nativeTagHistoryQuery(localized, "")))
	require.Len(t, local.Entries, 1)
	assert.Equal(t, created.LocaleRevisionID, local.Entries[0].Head.RevisionID)
	assert.NotEmpty(t, local.Entries[0].CreatedAt)
	assertTagHistoryRejectsCrossScope(t, request, shared, localized, actor, after)

	public := authorCreationHTTP{endpoint: endpoint, token: "", origin: "", cookies: nil}
	assert.Contains(t, string(public.reply(t, nativeTagHistoryQuery(shared, "")).body), `"code":"UNAUTHENTICATED"`)
}

func nativeTagHistoryQuery(scope, pagination string) string {
	return fmt.Sprintf(`{adminTagHistory(scope:%s,%s){
        entries{head{revisionId version}action createdAt}endCursor hasNextPage}}`, scope, pagination)
}

func readNativeTagHistory(t *testing.T, reply fixtureReply) nativeTagHistoryPage {
	t.Helper()

	var envelope struct {
		Data struct {
			Page nativeTagHistoryPage `json:"adminTagHistory"`
		} `json:"data"`
	}

	require.NoError(t, json.Unmarshal(reply.body, &envelope))

	return envelope.Data.Page
}

func assertTagHistoryRejectsCrossScope(
	t *testing.T, request authorCreationHTTP, shared, localized, foreignID, after string,
) {
	t.Helper()

	for _, query := range []string{
		nativeTagHistoryQuery(localized, after),
		nativeTagHistoryQuery(fmt.Sprintf("{id:%q}", foreignID), after),
		nativeTagHistoryQuery(shared, "first:0"),
		nativeTagHistoryQuery(shared, "first:101"),
		nativeTagHistoryQuery(shared, `after:""`),
		nativeTagHistoryQuery(shared, `after:"invalid"`),
		nativeTagHistoryQuery(`{id:"invalid-history-scope"}`, ""),
	} {
		assert.Contains(t, string(request.reply(t, query).body), `"code":"BAD_REQUEST"`)
	}
}

func assertTagHistoryCursor(
	t *testing.T, request authorCreationHTTP, created nativeTagReceipt, first nativeTagHistoryPage,
) {
	t.Helper()

	head := first.Entries[0].Head
	value := fmt.Sprintf("tags:1|%s||%s|%s", created.TagID, head.Version, head.RevisionID)
	assert.Equal(t, base64.RawURLEncoding.EncodeToString([]byte(value)), *first.EndCursor)
	_, err := time.Parse(time.RFC3339Nano, first.Entries[0].CreatedAt)
	require.NoError(t, err)

	legacy := fmt.Sprintf("1|%s||%s|%s", created.TagID, head.Version, head.RevisionID)
	after := fmt.Sprintf("after:%q", base64.RawURLEncoding.EncodeToString([]byte(legacy)))
	query := nativeTagHistoryQuery(fmt.Sprintf("{id:%q}", created.TagID), after)
	assert.Contains(t, string(request.reply(t, query).body), `"code":"BAD_REQUEST"`)
}
