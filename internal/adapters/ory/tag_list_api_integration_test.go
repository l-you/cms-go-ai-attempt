//go:build integration

package ory_test

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/identity"
)

type nativeTagListEntry struct {
	ID         string  `json:"id"`
	Identifier string  `json:"identifier"`
	Title      *string `json:"title"`
	Retired    bool    `json:"retired"`
}

type nativeTagListPage struct {
	Entries     []nativeTagListEntry `json:"entries"`
	EndCursor   *string              `json:"endCursor"`
	HasNextPage bool                 `json:"hasNextPage"`
}

func TestAdminTagsNativeGraphQL(t *testing.T) {
	t.Parallel()

	native := startOryFixture(t)
	editor := native.createPasswordIdentity(t)
	session := native.loginNative(t, editor)
	fixture, _ := isolateProvisionCMS(t, native)
	insertIsolatedMapping(t, fixture, editor, identity.Editor)
	endpoint, _ := startProvisionAPIProcess(t, fixture)
	request := authorCreationHTTP{endpoint: endpoint, token: session.token, origin: "", cookies: nil}
	firstTag := readNativeTagReceipt(t, request.reply(t,
		nativeCreateTagQuery(authorCreateClientID, "First", "First title")))
	create := strings.Replace(
		nativeCreateTagQuery(authorCreateOtherClientID, "Second", "Друга"), "locale:EN_US", "locale:UK_UA", 1)
	secondTag := readNativeTagReceipt(t, request.reply(t, create))
	target := nativeTagTarget(firstTag.TagID, firstTag.GlobalRevisionID, "1", "")
	retire := nativeTagMutation("retireTag", fmt.Sprintf(`{commandId:%q,target:%s}`, authorCreateClientID, target))
	require.True(t, readNativeTagWrite(t, request.reply(t, retire)).Retired)
	first := readNativeTagList(t, request.reply(t, nativeTagListQuery("EN_US", "first:1")))
	require.Len(t, first.Entries, 1)
	require.NotNil(t, first.EndCursor)
	require.True(t, first.HasNextPage)
	after := fmt.Sprintf("first:1,after:%q", *first.EndCursor)
	last := readNativeTagList(t, request.reply(t, nativeTagListQuery("EN_US", after)))
	require.Len(t, last.Entries, 1)
	require.NotNil(t, last.EndCursor)
	assert.False(t, last.HasNextPage)

	expected := []string{firstTag.TagID, secondTag.TagID}
	slices.Sort(expected)
	assert.Equal(t, expected, []string{first.Entries[0].ID, last.Entries[0].ID})
	assertTagListTitles(t, firstTag, secondTag, first.Entries[0], last.Entries[0])
	assertTagListContinuations(t, request, first, last)

	public := authorCreationHTTP{endpoint: endpoint, token: "", origin: "", cookies: nil}
	assert.Contains(t, string(public.reply(t, nativeTagListQuery("EN_US", "")).body), `"code":"UNAUTHENTICATED"`)

	_, err := fixture.database.admin.Exec(t.Context(), "UPDATE public.locales SET enabled = false WHERE code = 'uk-UA'")
	require.NoError(t, err)
	ukrainian := readNativeTagList(t, request.reply(t, nativeTagListQuery("UK_UA", "")))
	require.Len(t, ukrainian.Entries, 2)

	for _, entry := range ukrainian.Entries {
		if entry.ID == secondTag.TagID {
			require.NotNil(t, entry.Title)
			assert.Equal(t, "Друга", *entry.Title)
		} else {
			assert.Nil(t, entry.Title)
		}
	}
}

func nativeTagListQuery(code, arguments string) string {
	selector := "locale:" + code
	if arguments != "" {
		selector += "," + arguments
	}

	return "{adminTags(" + selector + "){entries{id identifier title retired} endCursor hasNextPage}}"
}

func readNativeTagList(t *testing.T, reply fixtureReply) nativeTagListPage {
	t.Helper()

	var envelope struct {
		Data struct {
			Page nativeTagListPage `json:"adminTags"`
		} `json:"data"`
	}

	require.NoError(t, json.Unmarshal(reply.body, &envelope))

	return envelope.Data.Page
}

func assertTagListTitles(t *testing.T, retired, active nativeTagReceipt, entries ...nativeTagListEntry) {
	t.Helper()

	rows := make(map[string]nativeTagListEntry, len(entries))
	for _, entry := range entries {
		rows[entry.ID] = entry
	}

	require.NotNil(t, rows[retired.TagID].Title)
	assert.Equal(t, "First title", *rows[retired.TagID].Title)
	assert.Equal(t, "First", rows[retired.TagID].Identifier)
	assert.True(t, rows[retired.TagID].Retired)
	assert.Equal(t, "Second", rows[active.TagID].Identifier)
	assert.Nil(t, rows[active.TagID].Title)
	assert.False(t, rows[active.TagID].Retired)
}

func assertTagListContinuations(t *testing.T, request authorCreationHTTP, first, last nativeTagListPage) {
	t.Helper()

	assert.Equal(t, base64.RawURLEncoding.EncodeToString([]byte("tags:1:en-US:"+first.Entries[0].ID)), *first.EndCursor)

	for _, arguments := range []string{"first:0", "first:101", `after:"invalid-cursor"`,
		fmt.Sprintf("after:%q", *first.EndCursor+"="),
		fmt.Sprintf("after:%q", base64.RawURLEncoding.EncodeToString([]byte("authors:1:en-US:"+first.Entries[0].ID))),
	} {
		assert.Contains(t, string(request.reply(t, nativeTagListQuery("EN_US", arguments)).body), `"code":"BAD_REQUEST"`)
	}

	wrongLocale := nativeTagListQuery("UK_UA", fmt.Sprintf("after:%q", *first.EndCursor))
	assert.Contains(t, string(request.reply(t, wrongLocale).body), `"code":"BAD_REQUEST"`)
	empty := readNativeTagList(t, request.reply(t, nativeTagListQuery("EN_US", fmt.Sprintf("after:%q", *last.EndCursor))))
	assert.Empty(t, empty.Entries)
	assert.Nil(t, empty.EndCursor)
	assert.False(t, empty.HasNextPage)
}
