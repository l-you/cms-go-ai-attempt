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

const translationEditCommandID = "880052ae-d32c-4b56-b82d-0dc711080918"
const translationRestoreCommandID = "880052ae-d32c-4b56-b82d-0dc711080919"

type nativeTranslationTarget struct {
	authorID, revisionID, version string
}

type nativeTranslationReceipt struct {
	AuthorID string `json:"authorId"`
	Locale   string `json:"locale"`
	Head     struct {
		RevisionID string `json:"revisionId"`
		Version    string `json:"version"`
	} `json:"head"`
}

func TestAuthorTranslationNativeGraphQL(t *testing.T) {
	t.Parallel()

	native := startOryFixture(t)
	editor := native.createPasswordIdentity(t)
	nativeSession := native.loginNative(t, editor)
	browserSession := native.loginBrowser(t, editor)
	fixture, _ := isolateProvisionCMS(t, native)
	actor := insertIsolatedMapping(t, fixture, editor, identity.Editor)
	endpoint, logs := startProvisionAPIProcess(t, fixture)
	bearer := authorCreationHTTP{endpoint: endpoint, token: nativeSession.token, origin: "", cookies: nil}
	browser := authorCreationHTTP{
		endpoint: endpoint, token: "", origin: fixtureAuthorOrigin, cookies: sessionCookies(browserSession),
	}
	created := readNativeAuthorReceipt(t, bearer.reply(t,
		nativeAuthorCreateQuery(actor, authorCreateClientID, "Translation writer", "Original")))

	target := nativeTranslationTarget{authorID: created.AuthorID, revisionID: created.LocaleRevisionID, version: "1"}
	edit := nativeAuthorTranslationEdit(target, translationEditCommandID, "Edited")
	assertAuthorTranslationAdmission(t, browser, edit)

	edited := browser.reply(t, edit)
	accepted := readNativeTranslationReceipt(t, edited, "editAuthorTranslation")
	assert.Equal(t, created.AuthorID, accepted.AuthorID)
	assert.Equal(t, "EN_US", accepted.Locale)
	assert.Equal(t, "2", accepted.Head.Version)
	assertAuthorTranslationConflicts(t, bearer, target, accepted)

	newTarget := nativeTranslationTarget{
		authorID: created.AuthorID, revisionID: accepted.Head.RevisionID, version: accepted.Head.Version,
	}
	unchanged := nativeAuthorTranslationEdit(newTarget, authorCreateClientID, "Edited")
	assert.JSONEq(t, string(edited.body), string(browser.reply(t, unchanged).body))

	differentAction := nativeAuthorTranslationRestore(newTarget, translationEditCommandID, created.LocaleRevisionID)
	assert.Contains(t, string(bearer.reply(t, differentAction).body), `"conflictCode":"COMMAND_CONFLICT"`)

	invalidSource := nativeAuthorTranslationRestore(newTarget, translationRestoreCommandID, created.GlobalRevisionID)
	assert.Contains(t, string(bearer.reply(t, invalidSource).body), `"code":"SOURCE_NOT_FOUND"`)

	restore := nativeAuthorTranslationRestore(newTarget, translationRestoreCommandID, created.LocaleRevisionID)
	restored := readNativeTranslationReceipt(t, bearer.reply(t, restore), "restoreAuthorTranslation")
	assert.Equal(t, "3", restored.Head.Version)
	assert.JSONEq(t, string(edited.body), string(bearer.reply(t, edit).body))
	assert.JSONEq(t, string(edited.body), string(bearer.reply(t, unchanged).body))

	assertNativeTranslationStorage(t, fixture, restored)
	assert.False(t, logs.contains(nativeSession.token))
	assert.False(t, logs.contains(browserSession.token))
}

func assertAuthorTranslationAdmission(t *testing.T, browser authorCreationHTTP, query string) {
	t.Helper()

	foreign := browser
	foreign.origin = "https://foreign.example.test"
	assert.Contains(t, string(foreign.reply(t, query).body), `"code":"ORIGIN_FORBIDDEN"`)

	anonymous := browser
	anonymous.cookies = nil
	assert.Contains(t, string(anonymous.reply(t, query).body), `"code":"UNAUTHENTICATED"`)
}

func assertAuthorTranslationConflicts(
	t *testing.T, bearer authorCreationHTTP, target nativeTranslationTarget, accepted nativeTranslationReceipt,
) {
	t.Helper()

	different := nativeAuthorTranslationEdit(target, translationEditCommandID, "Different")
	assert.Contains(t, string(bearer.reply(t, different).body), `"conflictCode":"COMMAND_CONFLICT"`)

	stale := nativeAuthorTranslationEdit(target, translationRestoreCommandID, "Stale")
	assert.JSONEq(t, fmt.Sprintf(`{"data":{"editAuthorTranslation":{
        "__typename":"AuthorTranslationStale","current":{"revisionId":%q,"version":"2"}}}}`,
		accepted.Head.RevisionID), string(bearer.reply(t, stale).body))

	target.version = "02"
	invalid := nativeAuthorTranslationEdit(target, translationRestoreCommandID, "Invalid")
	assert.Contains(t, string(bearer.reply(t, invalid).body), `"field":"EXPECTED_VERSION"`)

	target.revisionID = "not-a-uuid"
	badUUID := nativeAuthorTranslationEdit(target, translationRestoreCommandID, "Invalid")
	reply := bearer.reply(t, badUUID)
	assert.Contains(t, string(reply.body), `"code":"BAD_REQUEST"`)
	assert.NotContains(t, string(reply.body), target.revisionID)
}

func nativeAuthorTranslationEdit(target nativeTranslationTarget, commandID, name string) string {
	return fmt.Sprintf(`mutation{editAuthorTranslation(input:{commandId:%q,target:%s,name:%q})%s}`,
		commandID, target.graphQL(), name, nativeTranslationSelection)
}

func nativeAuthorTranslationRestore(target nativeTranslationTarget, commandID, sourceID string) string {
	return fmt.Sprintf(`mutation{restoreAuthorTranslation(input:{commandId:%q,target:%s,sourceRevisionId:%q})%s}`,
		commandID, target.graphQL(), sourceID, nativeTranslationSelection)
}

func (target nativeTranslationTarget) graphQL() string {
	return fmt.Sprintf(`{authorId:%q,locale:EN_US,expectedRevisionId:%q,expectedVersion:%q}`,
		target.authorID, target.revisionID, target.version)
}

const nativeTranslationSelection = `{
    __typename
    ... on AuthorTranslationAccepted { authorId locale head { revisionId version } }
    ... on AuthorTranslationStale { current { revisionId version } }
    ... on AuthorTranslationRejected { code }
    ... on AuthorTranslationInvalidInput { field }
    ... on CommandConflict { conflictCode:code }
}`

func readNativeTranslationReceipt(t *testing.T, reply fixtureReply, field string) nativeTranslationReceipt {
	t.Helper()

	var envelope struct {
		Data map[string]nativeTranslationReceipt `json:"data"`
	}

	require.NoError(t, json.Unmarshal(reply.body, &envelope))
	receipt, ok := envelope.Data[field]
	require.True(t, ok)
	require.NotEmpty(t, receipt.Head.RevisionID)

	return receipt
}

func assertNativeTranslationStorage(t *testing.T, fixture *oryFixture, receipt nativeTranslationReceipt) {
	t.Helper()

	var title string

	var writes, audit int

	err := fixture.database.admin.QueryRow(t.Context(), `SELECT
        (SELECT display_title FROM public.search_documents WHERE subject_id = $1 AND author_locale_revision_id = $2),
        (SELECT count(*) FROM public.idempotency_keys WHERE operation_code = 5 AND result_author_id = $1),
        (SELECT count(*) FROM public.audit_events WHERE operation_code = 5 AND target_author_id = $1)`,
		receipt.AuthorID, receipt.Head.RevisionID).Scan(&title, &writes, &audit)
	require.NoError(t, err)
	assert.Equal(t, "Original", title)
	assert.Equal(t, 3, writes)
	assert.Equal(t, 2, audit)
}
