//go:build integration

package ory_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/RevoTale/cms-go/internal/core/identity"
)

func TestAuthorTranslationAddNativeGraphQL(t *testing.T) {
	t.Parallel()

	native := startOryFixture(t)
	editor := native.createPasswordIdentity(t)
	session := native.loginNative(t, editor)
	browserSession := native.loginBrowser(t, editor)
	fixture, _ := isolateProvisionCMS(t, native)
	actor := insertIsolatedMapping(t, fixture, editor, identity.Editor)
	endpoint, _ := startProvisionAPIProcess(t, fixture)
	bearer := authorCreationHTTP{endpoint: endpoint, token: session.token, origin: "", cookies: nil}
	public := authorCreationHTTP{endpoint: endpoint, token: "", origin: "", cookies: nil}
	created := readNativeAuthorReceipt(t, bearer.reply(t,
		nativeAuthorCreateQuery(actor, authorCreateClientID, "Locale author", "Original")))

	assertNoPublicAuthor(t, public, "locale-author", "UK_UA")

	browser := authorCreationHTTP{
		endpoint: endpoint, token: "", origin: fixtureAuthorOrigin, cookies: sessionCookies(browserSession),
	}
	add := nativeAddAuthorTranslation(created.AuthorID, translationEditCommandID, "Автор")
	assertAuthorTranslationAdmission(t, browser, add)

	added := browser.reply(t, add)
	accepted := readNativeTranslationReceipt(t, added, "addAuthorTranslation")
	assert.Equal(t, created.AuthorID, accepted.AuthorID)
	assert.Equal(t, "UK_UA", accepted.Locale)
	assert.Equal(t, "1", accepted.Head.Version)

	found := public.reply(t, nativePublicAuthorQuery("locale-author", "UK_UA"))
	assert.JSONEq(t, fmt.Sprintf(`{"data":{"publicAuthorBySlug":{
        "id":%q,"slug":"locale-author","locale":"UK_UA","name":"Автор","bio":null,"avatar":null}}}`,
		created.AuthorID), string(found.body))
	assertNativeAddAuthorTranslationConflicts(t, bearer, created.AuthorID, accepted)

	target := nativeTranslationTarget{authorID: created.AuthorID, revisionID: accepted.Head.RevisionID, version: "1"}
	edit := strings.Replace(nativeAuthorTranslationEdit(target, translationRestoreCommandID, "Редактор"),
		"locale:EN_US", "locale:UK_UA", 1)
	edited := readNativeTranslationReceipt(t, bearer.reply(t, edit), "editAuthorTranslation")
	assert.Equal(t, "2", edited.Head.Version)
	assert.JSONEq(t, string(added.body), string(bearer.reply(t, add).body))
}

func assertNativeAddAuthorTranslationConflicts(
	t *testing.T, request authorCreationHTTP, authorID string, accepted nativeTranslationReceipt,
) {
	t.Helper()

	duplicate := nativeAddAuthorTranslation(authorID, translationRestoreCommandID, "Повтор")
	assert.JSONEq(t, fmt.Sprintf(`{"data":{"addAuthorTranslation":{
        "__typename":"AuthorTranslationStale","current":{"revisionId":%q,"version":"1"}}}}`,
		accepted.Head.RevisionID), string(request.reply(t, duplicate).body))

	changed := nativeAddAuthorTranslation(authorID, translationEditCommandID, "Інше імʼя")
	assert.Contains(t, string(request.reply(t, changed).body), `"conflictCode":"COMMAND_CONFLICT"`)

	invalid := nativeAddAuthorTranslation("not-a-uuid", translationRestoreCommandID, "Автор")
	reply := request.reply(t, invalid)
	assert.Contains(t, string(reply.body), `"code":"BAD_REQUEST"`)
	assert.NotContains(t, string(reply.body), "not-a-uuid")
}

func nativeAddAuthorTranslation(authorID, commandID, name string) string {
	return fmt.Sprintf(`mutation{addAuthorTranslation(input:{commandId:%q,authorId:%q,locale:UK_UA,name:%q})%s}`,
		commandID, authorID, name, nativeTranslationSelection)
}
