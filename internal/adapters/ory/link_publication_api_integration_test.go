//go:build integration

package ory_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/identity"
)

func TestExternalLinkPublicationNativeGraphQL(t *testing.T) {
	t.Parallel()

	native := startOryFixture(t)
	editor := native.createPasswordIdentity(t)
	session := native.loginNative(t, editor)
	fixture, _ := isolateProvisionCMS(t, native)
	actor := insertIsolatedMapping(t, fixture, editor, identity.Editor)
	endpoint, _ := startProvisionAPIProcess(t, fixture)
	client := authorCreationHTTP{endpoint: endpoint, token: session.token, origin: "", cookies: nil}
	create := nativeCreateExternalLinkQuery(authorCreateClientID, nativeLinkIRI, nativeLinkTitle)
	link := readNativeExternalLinkReceipt(t, client.reply(t, create))
	author := createPostFixtureAuthor(t, client, actor)
	query := nativeCreatePostQuery(authorCreateClientID, author, "linked-publication")
	markdown := fmt.Sprintf("%q", "[Source](external_link://"+link.ExternalLinkID+")")
	post := readNativePublishDraft(t, client.reply(t, strings.Replace(query, `"Initial draft"`, markdown, 1)))

	publish := nativePublishQuery(authorCreateOtherClientID, post, "LOCALE_AND_SHARED")
	require.Contains(t, string(client.reply(t, publish).body), `"__typename":"PostPublished"`)

	retire := nativeRetireLinkQuery(link)
	anonymous := authorCreationHTTP{endpoint: endpoint, token: "", origin: fixtureAuthorOrigin, cookies: nil}
	require.Contains(t, string(anonymous.reply(t, retire).body), `"code":"UNAUTHENTICATED"`)
	require.Contains(t, string(client.reply(t, retire).body), `"code":"REFERENCED"`)

	unpublish := nativeUnpublishQuery(authorCreateClientID, post, "EN_US")
	require.Contains(t, string(client.reply(t, unpublish).body), `"__typename":"PostUnpublished"`)
	accepted := client.reply(t, retire)
	require.Contains(t, string(accepted.body), `"__typename":"ExternalLinkWritten"`)
	require.Contains(t, string(accepted.body), `"retired":true`)
	require.JSONEq(t, string(accepted.body), string(client.reply(t, retire).body))

	assertNativeExternalLinkPublicationRestore(t, client, post, link, accepted)
}

func nativeRetireLinkQuery(link nativeExternalLinkReceipt) string {
	return fmt.Sprintf(`mutation { retireExternalLink(input:{commandId:%q,
		target:{linkId:%q,expectedRevisionId:%q,expectedVersion:"1"}}) {
		__typename ... on ExternalLinkWritten { retired head { revisionId } }
		... on ExternalLinkWriteRejected { code }
	}}`, authorCreateClientID, link.ExternalLinkID, link.GlobalRevisionID)
}

func assertNativeExternalLinkPublicationRestore(
	t *testing.T, client authorCreationHTTP, post nativePublishDraft,
	link nativeExternalLinkReceipt, archived fixtureReply,
) {
	t.Helper()

	publish := nativePublishQuery(authorCreateClientID, post, "LOCALE_AND_SHARED")
	require.Contains(t, string(client.reply(t, publish).body), `"code":"EXTERNAL_LINK_UNAVAILABLE"`)

	oldHead := nativeAppliedLinkHead(t, archived, "retireExternalLink")
	restore := nativeLinkPublicationRestore(link, oldHead, "2", link.GlobalRevisionID, authorCreateClientID)
	active := client.reply(t, restore)
	require.Contains(t, string(active.body), `"retired":false`)
	require.Contains(t, string(client.reply(t, publish).body), `"__typename":"PostPublished"`)

	current := nativeAppliedLinkHead(t, active, "restoreExternalLink")
	restore = nativeLinkPublicationRestore(link, current, "3", oldHead, authorCreateOtherClientID)
	require.Contains(t, string(client.reply(t, restore).body), `"code":"REFERENCED"`)
}

func nativeAppliedLinkHead(t *testing.T, reply fixtureReply, field string) string {
	t.Helper()

	var envelope struct {
		Data map[string]struct {
			Head struct {
				ID string `json:"revisionId"`
			} `json:"head"`
		} `json:"data"`
	}

	require.NoError(t, json.Unmarshal(reply.body, &envelope))
	require.NotEmpty(t, envelope.Data[field].Head.ID)

	return envelope.Data[field].Head.ID
}

func nativeLinkPublicationRestore(link nativeExternalLinkReceipt, head, version, source, command string) string {
	return fmt.Sprintf(`mutation { restoreExternalLink(input:{commandId:%q,sourceRevisionId:%q,
		target:{linkId:%q,expectedRevisionId:%q,expectedVersion:%q}}) {
		__typename ... on ExternalLinkRestored { retired head { revisionId } }
		... on ExternalLinkRestoreRejected { code }
	}}`, command, source, link.ExternalLinkID, head, version)
}
