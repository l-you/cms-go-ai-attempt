//go:build integration

package ory_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/identity"
)

func TestPublicExternalLinkNativeGraphQLUsesExactLocale(t *testing.T) {
	t.Parallel()

	native := startOryFixture(t)
	editor := native.createPasswordIdentity(t)
	session := native.loginNative(t, editor)
	fixture, _ := isolateProvisionCMS(t, native)
	insertIsolatedMapping(t, fixture, editor, identity.Editor)
	endpoint, _ := startProvisionAPIProcess(t, fixture)
	bearer := authorCreationHTTP{endpoint: endpoint, token: session.token, origin: "", cookies: nil}
	public := authorCreationHTTP{endpoint: endpoint, token: "", origin: "", cookies: nil}
	create := nativeCreateExternalLinkQuery(authorCreateClientID, nativeLinkIRI, nativeLinkTitle)
	receipt := readNativeExternalLinkReceipt(t, bearer.reply(t, create))

	ukrainian := nativePublicExternalLinkQuery(receipt.ExternalLinkID, "UK_UA")
	assert.JSONEq(t, fmt.Sprintf(`{"data":{"publicExternalLink":{"id":%q,"targetUrl":%q,"locale":"UK_UA","title":%q}}}`,
		receipt.ExternalLinkID, nativeLinkURI, nativeLinkTitle), string(public.reply(t, ukrainian).body))
	assert.JSONEq(t, `{"data":{"publicExternalLink":null}}`,
		string(public.reply(t, nativePublicExternalLinkQuery(receipt.ExternalLinkID, "EN_US")).body))

	_, err := fixture.database.admin.Exec(t.Context(), "UPDATE public.locales SET enabled = false WHERE code = 'uk-UA'")
	require.NoError(t, err)
	assert.JSONEq(t, `{"data":{"publicExternalLink":null}}`, string(public.reply(t, ukrainian).body))
}

func nativePublicExternalLinkQuery(id, code string) string {
	return fmt.Sprintf(`{ publicExternalLink(selector:{id:%q,locale:%s}) { id targetUrl locale title } }`, id, code)
}
