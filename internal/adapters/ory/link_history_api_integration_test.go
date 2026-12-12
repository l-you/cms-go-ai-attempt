//go:build integration

package ory_test

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func assertNativeExternalLinkHistory(
	t *testing.T, bearer authorCreationHTTP, receipt nativeExternalLinkReceipt, retiredRevision string,
) {
	t.Helper()

	shared := fmt.Sprintf("{id:%q}", receipt.ExternalLinkID)
	localized := fmt.Sprintf("{id:%q,locale:UK_UA}", receipt.ExternalLinkID)
	first := readNativeExternalLinkHistory(t, bearer.reply(t, nativeExternalLinkHistoryQuery(shared, "first:1")))
	require.Len(t, first.Entries, 1)
	assert.Equal(t, retiredRevision, first.Entries[0].Head.RevisionID)
	assert.Equal(t, "DELETE", first.Entries[0].Action)
	assert.NotEmpty(t, first.Entries[0].CreatedAt)
	assert.True(t, first.HasNextPage)
	require.NotNil(t, first.EndCursor)

	after := fmt.Sprintf("first:1,after:%q", *first.EndCursor)
	last := readNativeExternalLinkHistory(t, bearer.reply(t, nativeExternalLinkHistoryQuery(shared, after)))
	require.Len(t, last.Entries, 1)
	assert.Equal(t, receipt.GlobalRevisionID, last.Entries[0].Head.RevisionID)
	assert.False(t, last.HasNextPage)

	local := readNativeExternalLinkHistory(t, bearer.reply(t, nativeExternalLinkHistoryQuery(localized, "")))
	require.Len(t, local.Entries, 1)
	assert.Equal(t, receipt.LocaleRevisionID, local.Entries[0].Head.RevisionID)
	assert.Contains(t, string(bearer.reply(t, nativeExternalLinkHistoryQuery(localized, after)).body),
		`"code":"BAD_REQUEST"`)

	anonymous := bearer
	anonymous.token = ""
	assert.Contains(t, string(anonymous.reply(t, nativeExternalLinkHistoryQuery(shared, "")).body),
		`"code":"UNAUTHENTICATED"`)
}

func nativeExternalLinkHistoryQuery(scope, pagination string) string {
	return fmt.Sprintf(`{adminExternalLinkHistory(scope:%s,%s){
        entries{head{revisionId version}action createdAt}endCursor hasNextPage}}`, scope, pagination)
}

func readNativeExternalLinkHistory(t *testing.T, reply fixtureReply) nativeTagHistoryPage {
	t.Helper()

	var envelope struct {
		Data struct {
			Page nativeTagHistoryPage `json:"adminExternalLinkHistory"`
		} `json:"data"`
	}

	require.NoError(t, json.Unmarshal(reply.body, &envelope))

	return envelope.Data.Page
}
