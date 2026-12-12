//go:build integration

package ory_test

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/identity"
)

func TestAdminExternalLinkIndexNativeGraphQL(t *testing.T) {
	t.Parallel()

	native := startOryFixture(t)
	editor := native.createPasswordIdentity(t)
	session := native.loginNative(t, editor)
	fixture, _ := isolateProvisionCMS(t, native)
	insertIsolatedMapping(t, fixture, editor, identity.Editor)
	endpoint, _ := startProvisionAPIProcess(t, fixture)
	bearer := authorCreationHTTP{endpoint: endpoint, token: session.token, origin: "", cookies: nil}
	anonymous := authorCreationHTTP{endpoint: endpoint, token: "", origin: "", cookies: nil}
	create := nativeCreateExternalLinkQuery(authorCreateClientID, nativeLinkIRI, nativeLinkTitle)
	created := readNativeExternalLinkReceipt(t, bearer.reply(t, create))
	second := nativeCreateExternalLinkQuery(authorCreateOtherClientID, "https://example.org/second", "Second")
	other := readNativeExternalLinkReceipt(t, bearer.reply(t, second))

	const fields = " { entries { id targetUrl title retired } endCursor hasNextPage } }"

	const firstPage = "{ adminExternalLinks(locale:UK_UA,first:1)" + fields

	assert.Contains(t, string(anonymous.reply(t, firstPage).body), `"code":"UNAUTHENTICATED"`)

	var payload struct {
		Data struct {
			Page struct {
				Cursor string `json:"endCursor"`
				More   bool   `json:"hasNextPage"`
			} `json:"adminExternalLinks"`
		} `json:"data"`
	}

	reply := bearer.reply(t, firstPage)
	require.NoError(t, json.Unmarshal(reply.body, &payload))
	cursor := payload.Data.Page.Cursor
	require.NotEmpty(t, cursor)
	require.True(t, payload.Data.Page.More)

	firstID := min(created.ExternalLinkID, other.ExternalLinkID)
	secondID := max(created.ExternalLinkID, other.ExternalLinkID)

	assert.Contains(t, string(reply.body), firstID)
	allLinks := bearer.reply(t, "{ adminExternalLinks(locale:UK_UA,first:2)"+fields)
	assert.Contains(t, string(allLinks.body), nativeLinkURI)
	assert.Contains(t, string(allLinks.body), nativeLinkTitle)

	next := fmt.Sprintf("{ adminExternalLinks(locale:UK_UA,first:1,after:%q)", cursor) + fields
	result := string(bearer.reply(t, next).body)
	assert.Contains(t, result, secondID)
	assert.NotContains(t, result, firstID)
	assert.Contains(t, result, `"hasNextPage":false`)

	wrongScope := fmt.Sprintf("{ adminExternalLinks(locale:EN_US,first:1,after:%q)", cursor) + fields
	assert.Contains(t, string(bearer.reply(t, wrongScope).body), `"code":"BAD_REQUEST"`)

	missingTitle := "{ adminExternalLinks(locale:EN_US,first:1)" + fields
	assert.Contains(t, string(bearer.reply(t, missingTitle).body), `"title":null`)

	oversized := "{ adminExternalLinks(locale:UK_UA,first:101)" + fields
	assert.Contains(t, string(bearer.reply(t, oversized).body), `"code":"BAD_REQUEST"`)
}
