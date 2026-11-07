//go:build integration

package ory_test

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/identity"
)

type nativeAuthorHistoryEntry struct {
	Head struct {
		RevisionID string `json:"revisionId"`
		Version    string `json:"version"`
	} `json:"head"`
	Action string `json:"action"`
}

type nativeAuthorHistoryPage struct {
	Entries     []nativeAuthorHistoryEntry `json:"entries"`
	EndCursor   *string                    `json:"endCursor"`
	HasNextPage bool                       `json:"hasNextPage"`
}

func TestAdminAuthorHistoryNativeGraphQL(t *testing.T) {
	t.Parallel()

	native := startOryFixture(t)
	editor := native.createPasswordIdentity(t)
	authenticated := native.loginNative(t, editor)
	fixture, _ := isolateProvisionCMS(t, native)
	actor := insertIsolatedMapping(t, fixture, editor, identity.Editor)
	endpoint, _ := startProvisionAPIProcess(t, fixture)
	request := authorCreationHTTP{endpoint: endpoint, token: authenticated.token, origin: "", cookies: nil}
	create := nativeAuthorCreateQuery(actor, authorCreateClientID, "History Author", "Ada")
	receipt := readNativeAuthorReceipt(t, request.reply(t, create))
	retireNativePublicAuthor(t, fixture, actor, receipt.AuthorID)

	shared := fmt.Sprintf("{id:%q}", receipt.AuthorID)
	localized := fmt.Sprintf("{id:%q,locale:EN_US}", receipt.AuthorID)
	firstQuery := nativeAuthorHistoryQuery(shared, "first:1")
	first := readNativeAuthorHistory(t, request.reply(t, firstQuery))
	require.Len(t, first.Entries, 1)
	assert.Equal(t, "2", first.Entries[0].Head.Version)
	assert.Equal(t, "DELETE", first.Entries[0].Action)
	assert.True(t, first.HasNextPage)
	assertAuthorHistoryCursor(t, receipt.AuthorID, first)

	after := fmt.Sprintf("first:1,after:%q", *first.EndCursor)
	second := readNativeAuthorHistory(t, request.reply(t, nativeAuthorHistoryQuery(shared, after)))
	require.Len(t, second.Entries, 1)
	assert.Equal(t, receipt.GlobalRevisionID, second.Entries[0].Head.RevisionID)
	assert.Equal(t, "CREATE", second.Entries[0].Action)
	assert.False(t, second.HasNextPage)
	require.NotNil(t, second.EndCursor)

	local := readNativeAuthorHistory(t, request.reply(t, nativeAuthorHistoryQuery(localized, "first:1")))
	require.Len(t, local.Entries, 1)
	assert.Equal(t, receipt.LocaleRevisionID, local.Entries[0].Head.RevisionID)

	emptyScope := fmt.Sprintf("{id:%q,locale:UK_UA}", receipt.AuthorID)
	empty := readNativeAuthorHistory(t, request.reply(t, nativeAuthorHistoryQuery(emptyScope, "")))
	assert.Empty(t, empty.Entries)
	assert.Nil(t, empty.EndCursor)
	assert.False(t, empty.HasNextPage)

	invalid := []string{
		nativeAuthorHistoryQuery(localized, after),
		nativeAuthorHistoryQuery(fmt.Sprintf("{id:%q}", actor), after),
		nativeAuthorHistoryQuery(shared, "first:0"),
		nativeAuthorHistoryQuery(shared, "first:101"),
		nativeAuthorHistoryQuery(shared, `after:""`),
		nativeAuthorHistoryQuery(shared, `after:"invalid"`),
	}
	for _, query := range invalid {
		assert.Contains(t, string(request.reply(t, query).body), `"code":"BAD_REQUEST"`)
	}

	public := authorCreationHTTP{endpoint: endpoint, token: "", origin: "", cookies: nil}
	assert.Contains(t, string(public.reply(t, firstQuery).body), `"code":"UNAUTHENTICATED"`)
}

func nativeAuthorHistoryQuery(scope, pagination string) string {
	return fmt.Sprintf(`{adminAuthorHistory(scope:%s,%s){entries{head{revisionId version}action}endCursor hasNextPage}}`,
		scope, pagination)
}

func readNativeAuthorHistory(t *testing.T, reply fixtureReply) nativeAuthorHistoryPage {
	t.Helper()

	var envelope struct {
		Data struct {
			Page nativeAuthorHistoryPage `json:"adminAuthorHistory"`
		} `json:"data"`
	}

	require.NoError(t, json.Unmarshal(reply.body, &envelope))

	return envelope.Data.Page
}

func assertAuthorHistoryCursor(t *testing.T, id string, page nativeAuthorHistoryPage) {
	t.Helper()

	require.NotNil(t, page.EndCursor)
	expected := fmt.Sprintf("1|%s||2|%s", id, page.Entries[0].Head.RevisionID)
	assert.Equal(t, base64.RawURLEncoding.EncodeToString([]byte(expected)), *page.EndCursor)
}
