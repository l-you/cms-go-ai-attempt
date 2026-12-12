//go:build integration

package ory_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/identity"
)

const nativeSharedSelection = `{
    __typename
    ... on AuthorSharedAccepted { authorId retired head { revisionId version } }
    ... on AuthorSharedStale { retired current { revisionId version } }
    ... on AuthorSharedRejected { code }
    ... on AuthorSharedInvalidInput { field }
    ... on CommandConflict { conflictCode:code }
}`

func TestAuthorSharedNativeGraphQL(t *testing.T) {
	t.Parallel()

	native := startOryFixture(t)
	editor := native.createPasswordIdentity(t)
	session := native.loginNative(t, editor)
	browserSession := native.loginBrowser(t, editor)
	fixture, _ := isolateProvisionCMS(t, native)
	actor := insertIsolatedMapping(t, fixture, editor, identity.Editor)
	endpoint, _ := startProvisionAPIProcess(t, fixture)
	bearer := authorCreationHTTP{endpoint: endpoint, token: session.token, origin: "", cookies: nil}
	browser := authorCreationHTTP{
		endpoint: endpoint, token: "", origin: fixtureAuthorOrigin, cookies: sessionCookies(browserSession),
	}
	public := authorCreationHTTP{endpoint: endpoint, token: "", origin: "", cookies: nil}
	created := readNativeAuthorReceipt(t, bearer.reply(t,
		nativeAuthorCreateQuery(actor, authorCreateClientID, "Shared author", "Name")))

	target := nativeTranslationTarget{authorID: created.AuthorID, revisionID: created.GlobalRevisionID, version: "1"}
	edit := nativeEditSharedAuthor(target, translationEditCommandID, actor, "New slug")
	assertAuthorTranslationAdmission(t, browser, edit)

	reply := browser.reply(t, edit)
	edited := readNativeTranslationReceipt(t, reply, "editAuthorShared")
	assert.Equal(t, created.AuthorID, edited.AuthorID)
	assert.Equal(t, "2", edited.Head.Version)
	assert.Contains(t, string(reply.body), `"retired":false`)
	assertNoPublicAuthor(t, public, "shared-author", "EN_US")

	assertNativeSharedConflicts(t, bearer, target, actor)
	assertNativeSharedRetireAndRestore(t, bearer, public, created.GlobalRevisionID, edited)
	assert.JSONEq(t, string(reply.body), string(bearer.reply(t, edit).body))
}

func assertNativeSharedConflicts(
	t *testing.T, request authorCreationHTTP, target nativeTranslationTarget, actor string,
) {
	t.Helper()

	stale := nativeEditSharedAuthor(target, translationRestoreCommandID, actor, "Stale")
	assert.Contains(t, string(request.reply(t, stale).body), `"__typename":"AuthorSharedStale"`)

	changed := nativeEditSharedAuthor(target, translationEditCommandID, actor, "Changed payload")
	assert.Contains(t, string(request.reply(t, changed).body), `"conflictCode":"COMMAND_CONFLICT"`)

	noncanonical := target
	noncanonical.version = "01"
	invalidVersion := nativeEditSharedAuthor(noncanonical, translationRestoreCommandID, actor, "Malformed version")
	assert.Contains(t, string(request.reply(t, invalidVersion).body), `"field":"EXPECTED_VERSION"`)

	target.revisionID = "not-a-shared-uuid"
	invalid := nativeEditSharedAuthor(target, translationRestoreCommandID, actor, "Malformed")
	reply := request.reply(t, invalid)
	assert.Contains(t, string(reply.body), `"code":"BAD_REQUEST"`)
	assert.NotContains(t, string(reply.body), target.revisionID)
}

func assertNativeSharedRetireAndRestore(
	t *testing.T, request, public authorCreationHTTP, initial string, edited nativeTranslationReceipt,
) {
	t.Helper()

	target := nativeTranslationTarget{
		authorID: edited.AuthorID, revisionID: edited.Head.RevisionID, version: edited.Head.Version,
	}
	retire := fmt.Sprintf(`mutation{retireAuthor(input:{commandId:%q,target:%s})%s}`,
		translationRestoreCommandID, nativeSharedTarget(target), nativeSharedSelection)
	retiredReply := request.reply(t, retire)
	retired := readNativeTranslationReceipt(t, retiredReply, "retireAuthor")
	assert.Contains(t, string(retiredReply.body), `"retired":true`)
	assert.Equal(t, "3", retired.Head.Version)
	assertNoPublicAuthor(t, public, "new-slug", "EN_US")

	target.revisionID, target.version = retired.Head.RevisionID, retired.Head.Version
	foreign := nativeRestoreSharedAuthor(target, authorCreateClientID, edited.AuthorID)
	assert.Contains(t, string(request.reply(t, foreign).body), `"code":"SOURCE_NOT_FOUND"`)

	restore := nativeRestoreSharedAuthor(target, authorCreateClientID, initial)
	restored := readNativeTranslationReceipt(t, request.reply(t, restore), "restoreAuthorShared")
	assert.Equal(t, "4", restored.Head.Version)
	found := public.reply(t, nativePublicAuthorQuery("shared-author", "EN_US"))
	require.Contains(t, string(found.body), `"name":"Name"`)
	assert.JSONEq(t, string(retiredReply.body), string(request.reply(t, retire).body))
}

func nativeRestoreSharedAuthor(target nativeTranslationTarget, commandID, sourceID string) string {
	return fmt.Sprintf(`mutation{restoreAuthorShared(input:{commandId:%q,target:%s,sourceRevisionId:%q})%s}`,
		commandID, nativeSharedTarget(target), sourceID, nativeSharedSelection)
}

func nativeEditSharedAuthor(target nativeTranslationTarget, commandID, actorID, slug string) string {
	return fmt.Sprintf(`mutation{editAuthorShared(input:{commandId:%q,target:%s,userId:%q,slug:%q})%s}`,
		commandID, nativeSharedTarget(target), actorID, slug, nativeSharedSelection)
}

func nativeSharedTarget(target nativeTranslationTarget) string {
	return fmt.Sprintf(`{authorId:%q,expectedRevisionId:%q,expectedVersion:%q}`,
		target.authorID, target.revisionID, target.version)
}

func TestAuthorSharedNativeGraphQLReturnsReferenced(t *testing.T) {
	t.Parallel()

	native := startOryFixture(t)
	editor := native.createPasswordIdentity(t)
	session := native.loginNative(t, editor)
	fixture, _ := isolateProvisionCMS(t, native)
	actor := insertIsolatedMapping(t, fixture, editor, identity.Editor)
	endpoint, _ := startProvisionAPIProcess(t, fixture)
	request := authorCreationHTTP{endpoint: endpoint, token: session.token, origin: "", cookies: nil}
	created := readNativeAuthorReceipt(t, request.reply(t,
		nativeAuthorCreateQuery(actor, authorCreateClientID, "Referenced author", "Name")))

	post := nativeCreatePostQuery(authorCreateOtherClientID, created.AuthorID, "author-reference")
	require.Contains(t, string(request.reply(t, post).body), `"__typename":"PostCreated"`)

	target := nativeTranslationTarget{authorID: created.AuthorID, revisionID: created.GlobalRevisionID, version: "1"}
	retire := fmt.Sprintf(`mutation{retireAuthor(input:{commandId:%q,target:%s})%s}`,
		translationRestoreCommandID, nativeSharedTarget(target), nativeSharedSelection)
	require.Contains(t, string(request.reply(t, retire).body), `"code":"REFERENCED"`)
}
