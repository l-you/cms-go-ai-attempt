//go:build integration

package ory_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/RevoTale/cms-go/internal/core/identity"
)

func TestTagWriteNativeGraphQL(t *testing.T) {
	t.Parallel()

	native := startOryFixture(t)
	editor := native.createPasswordIdentity(t)
	session := native.loginNative(t, editor)
	browserSession := native.loginBrowser(t, editor)
	fixture, _ := isolateProvisionCMS(t, native)
	insertIsolatedMapping(t, fixture, editor, identity.Editor)
	endpoint, logs := startProvisionAPIProcess(t, fixture)
	browser := authorCreationHTTP{
		endpoint: endpoint, token: "", origin: fixtureAuthorOrigin, cookies: sessionCookies(browserSession),
	}
	bearer := authorCreationHTTP{endpoint: endpoint, token: session.token, origin: "", cookies: nil}
	created := readNativeTagReceipt(t, browser.reply(t, nativeCreateTagQuery(authorCreateClientID, "Before", "Title")))
	query := nativeEditTagIdentifier(created, authorCreateOtherClientID, "After")
	assertAuthorTranslationAdmission(t, browser, query)

	edited := browser.reply(t, query)
	assert.Contains(t, string(edited.body), `"__typename":"TagWriteAccepted"`)
	assert.Contains(t, string(edited.body), `"version":"2"`)
	assert.JSONEq(t, string(edited.body), string(bearer.reply(t, query).body))
	malformed := browser.reply(t, nativeEditTagIdentifier(created, "invalid-tag-command", "Ignored"))
	assert.Contains(t, string(malformed.body), `"code":"BAD_REQUEST"`)
	assert.NotContains(t, string(malformed.body), "invalid-tag-command")
	assertNativeTagWriteValidation(t, bearer, created, readNativeTagWrite(t, edited))
	assert.False(t, logs.contains(session.token))
	assert.False(t, logs.contains(browserSession.token))
}

func nativeEditTagIdentifier(target nativeTagReceipt, commandID, name string) string {
	return nativeTagMutation("editTagIdentifier", fmt.Sprintf(
		`{commandId:%q,target:%s,identifier:%q}`, commandID,
		nativeTagTarget(target.TagID, target.GlobalRevisionID, "1", ""), name))
}
