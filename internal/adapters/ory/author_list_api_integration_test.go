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

type nativeAuthorListEntry struct {
	ID      string  `json:"id"`
	Slug    string  `json:"slug"`
	Name    *string `json:"name"`
	Retired bool    `json:"retired"`
}

type nativeAuthorListPage struct {
	Entries     []nativeAuthorListEntry `json:"entries"`
	EndCursor   *string                 `json:"endCursor"`
	HasNextPage bool                    `json:"hasNextPage"`
}

func TestAdminAuthorsNativeGraphQL(t *testing.T) {
	const (
		english       = "EN_US"
		ukrainian     = "UK_UA"
		secondCommand = "bb7b7cf7-b850-4904-8196-6a3670e0e90b"
	)

	t.Parallel()

	native := startOryFixture(t)
	editor := native.createPasswordIdentity(t)
	authenticated := native.loginNative(t, editor)
	fixture, _ := isolateProvisionCMS(t, native)
	actor := insertIsolatedMapping(t, fixture, editor, identity.Editor)
	endpoint, _ := startProvisionAPIProcess(t, fixture)
	request := authorCreationHTTP{endpoint: endpoint, token: authenticated.token, origin: "", cookies: nil}

	create := nativeAuthorCreateQuery(actor, authorCreateClientID, "First Writer", "Ada")
	firstAuthor := readNativeAuthorReceipt(t, request.reply(t, create))
	create = nativeAuthorCreateQuery(actor, secondCommand, "Second Writer", "Леся")
	create = strings.Replace(create, "locale:EN_US", "locale:"+ukrainian, 1)
	secondAuthor := readNativeAuthorReceipt(t, request.reply(t, create))
	retireNativePublicAuthor(t, fixture, actor, firstAuthor.AuthorID)

	query := nativeAuthorListQuery(english, "first:1")
	first := readNativeAuthorList(t, request.reply(t, query))
	require.Len(t, first.Entries, 1)
	require.NotNil(t, first.EndCursor)
	require.True(t, first.HasNextPage)
	assert.Equal(t, base64.RawURLEncoding.EncodeToString([]byte("authors:1:en-US:"+first.Entries[0].ID)), *first.EndCursor)

	after := fmt.Sprintf("first:1,after:%q", *first.EndCursor)
	last := readNativeAuthorList(t, request.reply(t, nativeAuthorListQuery(english, after)))
	require.Len(t, last.Entries, 1)
	assert.False(t, last.HasNextPage)
	assert.NotNil(t, last.EndCursor)

	expectedIDs := []string{firstAuthor.AuthorID, secondAuthor.AuthorID}
	slices.Sort(expectedIDs)

	actualIDs := []string{first.Entries[0].ID, last.Entries[0].ID}
	assert.Equal(t, expectedIDs, actualIDs)
	assertAuthorListLocale(t, firstAuthor, secondAuthor, first.Entries[0], last.Entries[0])

	translated := readNativeAuthorList(t, request.reply(t, nativeAuthorListQuery(ukrainian, "")))
	assertAuthorListUkrainian(t, secondAuthor.AuthorID, translated.Entries)

	wrongLocale := request.reply(t, nativeAuthorListQuery(ukrainian, after))
	assert.Contains(t, string(wrongLocale.body), `"code":"BAD_REQUEST"`)
	invalidPage := request.reply(t, nativeAuthorListQuery(english, "first:101"))
	assert.Contains(t, string(invalidPage.body), `"code":"BAD_REQUEST"`)

	public := authorCreationHTTP{endpoint: endpoint, token: "", origin: "", cookies: nil}
	assert.Contains(t, string(public.reply(t, query).body), `"code":"UNAUTHENTICATED"`)
}

func assertAuthorListLocale(
	t *testing.T, retired, active nativeAuthorReceipt, first, last nativeAuthorListEntry,
) {
	t.Helper()

	rows := map[string]nativeAuthorListEntry{first.ID: first, last.ID: last}
	english := rows[retired.AuthorID]
	require.NotNil(t, english.Name)
	assert.Equal(t, "Ada", *english.Name)
	assert.Equal(t, "first-writer", english.Slug)
	assert.True(t, english.Retired)

	remaining := rows[active.AuthorID]
	assert.Equal(t, "second-writer", remaining.Slug)
	assert.Nil(t, remaining.Name)
	assert.False(t, remaining.Retired)
}

func assertAuthorListUkrainian(t *testing.T, translatedID string, entries []nativeAuthorListEntry) {
	t.Helper()

	require.Len(t, entries, 2)

	for _, row := range entries {
		if row.ID == translatedID {
			require.NotNil(t, row.Name)
			assert.Equal(t, "Леся", *row.Name)
		} else {
			assert.Nil(t, row.Name)
		}
	}
}

func nativeAuthorListQuery(code, pagination string) string {
	return fmt.Sprintf(`{adminAuthors(locale:%s,%s){entries{id slug name retired}endCursor hasNextPage}}`,
		code, pagination)
}

func readNativeAuthorList(t *testing.T, reply fixtureReply) nativeAuthorListPage {
	t.Helper()

	var envelope struct {
		Data struct {
			Page nativeAuthorListPage `json:"adminAuthors"`
		} `json:"data"`
	}

	require.NoError(t, json.Unmarshal(reply.body, &envelope))

	return envelope.Data.Page
}
