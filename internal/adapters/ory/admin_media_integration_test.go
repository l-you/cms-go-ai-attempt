//go:build integration && (s3integration || adminbrowser)

package ory_test

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

func assertEditorialMediaHistory(t *testing.T, anonymous, editor authorCreationHTTP, mediaID string) {
	t.Helper()

	scope := fmt.Sprintf(`{id:%q,locale:DE_DE}`, mediaID)
	current := fmt.Sprintf(`{adminMediaText(scope:%s){alt head{version}}}`, scope)
	require.Contains(t, string(anonymous.reply(t, current).body), `"code":"UNAUTHENTICATED"`)
	response := editor.reply(t, current)
	require.Contains(t, string(response.body), `"alt":"Ein neuer Text"`)
	require.Contains(t, string(response.body), `"version":"2"`)

	query := fmt.Sprintf(`{adminMediaHistory(scope:%s,first:1){entries{head{version}} endCursor hasNextPage}}`, scope)
	require.Contains(t, string(anonymous.reply(t, query).body), `"code":"UNAUTHENTICATED"`)
	cursor := readEditorialMediaCursor(t, editor.reply(t, query))
	next := fmt.Sprintf(`{adminMediaHistory(scope:%s,first:1,after:%q){entries{head{revisionId version}}}}`, scope, cursor)
	revisionID := readEditorialMediaPriorRevision(t, editor.reply(t, next))

	detail := fmt.Sprintf(`{adminMediaRevision(selector:{scope:%s,revisionId:%q}){alt caption}}`, scope, revisionID)
	require.Contains(t, string(anonymous.reply(t, detail).body), `"code":"UNAUTHENTICATED"`)
	require.Contains(t, string(editor.reply(t, detail).body), `"alt":"Ein Kater"`)

	other := fmt.Sprintf(`{id:%q,locale:EN_US}`, mediaID)
	bad := fmt.Sprintf(`{adminMediaHistory(scope:%s,first:1,after:%q){endCursor}}`, other, cursor)
	require.Contains(t, string(editor.reply(t, bad).body), `"code":"BAD_REQUEST"`)

	missing := fmt.Sprintf(`{adminMediaRevision(selector:{scope:%s,revisionId:%q}){alt}}`, other, revisionID)
	require.Contains(t, string(editor.reply(t, missing).body), `"adminMediaRevision":null`)
}

func readEditorialMediaCursor(t *testing.T, reply fixtureReply) string {
	t.Helper()

	var response struct {
		Data struct {
			History struct {
				Cursor string `json:"endCursor"`
				Next   bool   `json:"hasNextPage"`
			} `json:"adminMediaHistory"`
		} `json:"data"`
	}

	require.NoError(t, json.Unmarshal(reply.body, &response))
	require.True(t, response.Data.History.Next)
	require.NotEmpty(t, response.Data.History.Cursor)

	return response.Data.History.Cursor
}

func readEditorialMediaPriorRevision(t *testing.T, reply fixtureReply) string {
	t.Helper()

	var response struct {
		Data struct {
			History struct {
				Entries []struct {
					Head struct {
						ID      string `json:"revisionId"`
						Version string `json:"version"`
					} `json:"head"`
				} `json:"entries"`
			} `json:"adminMediaHistory"`
		} `json:"data"`
	}

	require.NoError(t, json.Unmarshal(reply.body, &response))
	require.Len(t, response.Data.History.Entries, 1)
	require.Equal(t, "1", response.Data.History.Entries[0].Head.Version)
	require.NotEmpty(t, response.Data.History.Entries[0].Head.ID)

	return response.Data.History.Entries[0].Head.ID
}
