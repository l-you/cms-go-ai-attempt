//go:build integration

package ory_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/identity"
)

func TestExternalLinkWriteNativeGraphQL(t *testing.T) {
	t.Parallel()

	native := startOryFixture(t)
	editor := native.createPasswordIdentity(t)
	session := native.loginNative(t, editor)
	fixture, _ := isolateProvisionCMS(t, native)
	insertIsolatedMapping(t, fixture, editor, identity.Editor)
	endpoint, _ := startProvisionAPIProcess(t, fixture)
	bearer := authorCreationHTTP{endpoint: endpoint, token: session.token, origin: "", cookies: nil}
	create := nativeCreateExternalLinkQuery(authorCreateClientID, nativeLinkIRI, nativeLinkTitle)
	link := readNativeExternalLinkReceipt(t, bearer.reply(t, create))

	assertExternalLinkTargetEdit(t, bearer, link)
	assertExternalLinkTitleEdit(t, bearer, link)

	add := fmt.Sprintf(`addExternalLinkLocale(input:{commandId:"019f3850-0000-7000-8000-000000000015",
        linkId:%q,locale:DE_DE,title:"Neu"})`, link.ExternalLinkID)
	_, err := fixture.database.admin.Exec(t.Context(), "UPDATE public.locales SET enabled = false WHERE code = 'de-DE'")
	require.NoError(t, err)
	assert.Contains(t, string(bearer.reply(t, nativeLinkWriteMutation(add)).body), `"code":"LOCALE_DISABLED"`)

	_, err = fixture.database.admin.Exec(t.Context(), "UPDATE public.locales SET enabled = true WHERE code = 'de-DE'")
	require.NoError(t, err)
	assert.Contains(t, string(bearer.reply(t, nativeLinkWriteMutation(add)).body), `"version":"1"`)

	public := authorCreationHTTP{endpoint: endpoint, token: "", origin: fixtureAuthorOrigin, cookies: nil}
	assert.Contains(t, string(public.reply(t, nativeLinkWriteMutation(add)).body), `"code":"UNAUTHENTICATED"`)
}

func assertExternalLinkTargetEdit(t *testing.T, bearer authorCreationHTTP, link nativeExternalLinkReceipt) {
	t.Helper()

	edit := fmt.Sprintf(`editExternalLinkTarget(input:{commandId:%q,target:{linkId:%q,
        expectedRevisionId:%q,expectedVersion:"1"},targetUrl:"HTTPS://BÜCHER.example:443/edited"})`,
		authorCreateClientID, link.ExternalLinkID, link.GlobalRevisionID)
	query := nativeLinkWriteMutation(edit)
	written := bearer.reply(t, query)
	assert.Contains(t, string(written.body), `"__typename":"ExternalLinkWritten"`)
	assert.Contains(t, string(written.body), `"version":"2"`)
	assert.JSONEq(t, string(written.body), string(bearer.reply(t, query).body))
	assertExternalLinkWriteConflicts(t, bearer, query)

	public := authorCreationHTTP{endpoint: bearer.endpoint, token: "", origin: "", cookies: nil}
	reply := public.reply(t, nativePublicExternalLinkQuery(link.ExternalLinkID, "UK_UA"))
	assert.Contains(t, string(reply.body), "https://xn--bcher-kva.example/edited")
}

func assertExternalLinkWriteConflicts(t *testing.T, bearer authorCreationHTTP, query string) {
	t.Helper()

	changed := strings.Replace(query, "/edited", "/changed", 1)
	conflict := bearer.reply(t, changed)
	assert.Contains(t, string(conflict.body), `"__typename":"CommandConflict"`)

	stale := strings.Replace(changed, authorCreateClientID, authorCreateOtherClientID, 1)
	staleReply := bearer.reply(t, stale)
	assert.Contains(t, string(staleReply.body), `"__typename":"ExternalLinkWriteStale"`)
	assert.Contains(t, string(staleReply.body), `"version":"2"`)

	invalid := strings.Replace(stale, `expectedVersion:"1"`, `expectedVersion:"0"`, 1)
	invalidReply := bearer.reply(t, invalid)
	assert.Contains(t, string(invalidReply.body), `"__typename":"ExternalLinkWriteInvalidInput"`)
	assert.Contains(t, string(invalidReply.body), `"field":"EXPECTED_VERSION"`)
}

func assertExternalLinkTitleEdit(t *testing.T, bearer authorCreationHTTP, link nativeExternalLinkReceipt) {
	t.Helper()

	edit := fmt.Sprintf(`editExternalLinkTitle(input:{commandId:%q,target:{linkId:%q,
        expectedRevisionId:%q,expectedVersion:"1",locale:UK_UA},title:"  Назва після змін  "})`,
		authorCreateOtherClientID, link.ExternalLinkID, link.LocaleRevisionID)
	query := nativeLinkWriteMutation(edit)
	written := bearer.reply(t, query)
	assert.Contains(t, string(written.body), `"locale":"UK_UA"`)
	assert.Contains(t, string(written.body), `"version":"2"`)

	public := authorCreationHTTP{endpoint: bearer.endpoint, token: "", origin: "", cookies: nil}
	reply := public.reply(t, nativePublicExternalLinkQuery(link.ExternalLinkID, "UK_UA"))
	assert.Contains(t, string(reply.body), `"title":"  Назва після змін  "`)
}

func nativeLinkWriteMutation(field string) string {
	return fmt.Sprintf(`mutation {%s {__typename
        ... on ExternalLinkWritten {locale head {revisionId version}}
        ... on ExternalLinkWriteRejected {code}
        ... on ExternalLinkWriteStale {current {revisionId version}}
        ... on ExternalLinkWriteInvalidInput {field}
    }}`, field)
}
