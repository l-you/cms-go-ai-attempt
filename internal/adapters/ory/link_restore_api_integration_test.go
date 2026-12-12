//go:build integration

package ory_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/RevoTale/cms-go/internal/core/identity"
)

func TestExternalLinkRestoreNativeGraphQL(t *testing.T) {
	t.Parallel()

	native := startOryFixture(t)
	editor := native.createPasswordIdentity(t)
	session := native.loginNative(t, editor)
	fixture, _ := isolateProvisionCMS(t, native)
	insertIsolatedMapping(t, fixture, editor, identity.Editor)
	endpoint, _ := startProvisionAPIProcess(t, fixture)
	bearer := authorCreationHTTP{endpoint: endpoint, token: session.token, origin: "", cookies: nil}
	create := nativeCreateExternalLinkQuery(authorCreateClientID, nativeLinkIRI, nativeLinkTitle)
	receipt := readNativeExternalLinkReceipt(t, bearer.reply(t, create))

	localized := nativeRestoreLinkQuery(authorCreateClientID, receipt, receipt.LocaleRevisionID, ",locale:UK_UA")
	restored := bearer.reply(t, localized)
	assert.Contains(t, string(restored.body), `"__typename":"ExternalLinkRestored"`)
	assert.Contains(t, string(restored.body), `"version":"2"`)
	assert.JSONEq(t, string(restored.body), string(bearer.reply(t, localized).body))

	stale := nativeRestoreLinkQuery(authorCreateOtherClientID, receipt, receipt.LocaleRevisionID, ",locale:UK_UA")
	assert.Contains(t, string(bearer.reply(t, stale).body), `"__typename":"ExternalLinkRestoreStale"`)

	changed := nativeRestoreLinkQuery(authorCreateClientID, receipt, receipt.GlobalRevisionID, "")
	assert.Contains(t, string(bearer.reply(t, changed).body), `"__typename":"CommandConflict"`)

	shared := nativeRestoreLinkQuery(authorCreateOtherClientID, receipt, receipt.GlobalRevisionID, "")
	assert.Contains(t, string(bearer.reply(t, shared).body), `"__typename":"ExternalLinkRestored"`)

	public := authorCreationHTTP{endpoint: endpoint, token: "", origin: "", cookies: nil}
	assert.Contains(t, string(public.reply(t, localized).body), `"code":"ORIGIN_FORBIDDEN"`)
	public.origin = fixtureAuthorOrigin
	assert.Contains(t, string(public.reply(t, localized).body), `"code":"UNAUTHENTICATED"`)
}

func nativeRestoreLinkQuery(command string, receipt nativeExternalLinkReceipt, revision, scope string) string {
	return fmt.Sprintf(`mutation { restoreExternalLink(input:{commandId:%q,sourceRevisionId:%q,
        target:{linkId:%q,expectedRevisionId:%q,expectedVersion:"1"%s}}) {
        __typename ... on ExternalLinkRestored { locale head { revisionId version } }
        ... on ExternalLinkRestoreStale { current { revisionId version } }
        ... on ExternalLinkRestoreRejected { code }
    }}`, command, revision, receipt.ExternalLinkID, revision, scope)
}
