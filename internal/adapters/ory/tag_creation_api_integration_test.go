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

type nativeTagReceipt struct {
	TagID            string `json:"tagId"`
	GlobalRevisionID string `json:"globalRevisionId"`
	LocaleRevisionID string `json:"localeRevisionId"`
}

func TestTagCreationNativeGraphQL(t *testing.T) {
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
	query := nativeCreateTagQuery(authorCreateClientID, "Go_18", "Language")
	assertAuthorTranslationAdmission(t, browser, query)

	created := browser.reply(t, query)
	receipt := readNativeTagReceipt(t, created)
	assert.JSONEq(t, string(created.body), string(bearer.reply(t, query).body))

	changed := nativeCreateTagQuery(authorCreateClientID, "go_18", "Language")
	assert.Contains(t, string(bearer.reply(t, changed).body), `"conflictCode":"COMMAND_CONFLICT"`)

	duplicate := nativeCreateTagQuery(authorCreateOtherClientID, "Go_18", "Other title")
	assert.Contains(t, string(browser.reply(t, duplicate).body), `"code":"IDENTIFIER_TAKEN"`)

	invalid := nativeCreateTagQuery(authorCreateOtherClientID, "tag-with-hyphen", "Invalid")
	assert.Contains(t, string(browser.reply(t, invalid).body), `"field":"IDENTIFIER"`)

	malformed := nativeCreateTagQuery("not-a-command-uuid", "Valid", "Malformed")
	reply := browser.reply(t, malformed)
	assert.Contains(t, string(reply.body), `"code":"BAD_REQUEST"`)
	assert.NotContains(t, string(reply.body), "not-a-command-uuid")

	assertNativeTagCreationStorage(t, fixture, receipt)
	assert.False(t, logs.contains(session.token))
	assert.False(t, logs.contains(browserSession.token))
}

func nativeCreateTagQuery(commandID, identifier, title string) string {
	return fmt.Sprintf(`mutation { createTag(input:{commandId:%q,identifier:%q,locale:EN_US,title:%q}) {
        __typename
        ... on TagCreated { tagId globalRevisionId localeRevisionId }
        ... on TagCreationInvalidInput { field }
        ... on TagCreationRejected { code }
        ... on CommandConflict { conflictCode:code }
    }}`, commandID, identifier, title)
}

func readNativeTagReceipt(t *testing.T, reply fixtureReply) nativeTagReceipt {
	t.Helper()

	var envelope struct {
		Data struct {
			Created nativeTagReceipt `json:"createTag"`
		} `json:"data"`
	}

	require.NoError(t, json.Unmarshal(reply.body, &envelope))
	created := envelope.Data.Created
	require.NotEmpty(t, created.TagID)
	require.NotEmpty(t, created.GlobalRevisionID)
	require.NotEmpty(t, created.LocaleRevisionID)

	return created
}

func assertNativeTagCreationStorage(t *testing.T, fixture *oryFixture, receipt nativeTagReceipt) {
	t.Helper()

	var tags, audits, receipts, projections int

	err := fixture.database.admin.QueryRow(t.Context(), `SELECT
        (SELECT count(*) FROM public.tags),
        (SELECT count(*) FROM public.audit_events WHERE operation_code = 7 AND target_tag_id = $1),
        (SELECT count(*) FROM public.idempotency_keys WHERE operation_code = 7 AND result_tag_id = $1),
        (SELECT count(*) FROM public.search_documents WHERE subject_kind = 3 AND subject_id = $1
            AND tag_global_revision_id = $2 AND tag_locale_revision_id = $3)`,
		receipt.TagID, receipt.GlobalRevisionID, receipt.LocaleRevisionID).
		Scan(&tags, &audits, &receipts, &projections)
	require.NoError(t, err)
	assert.Equal(t, []int{1, 1, 1, 1}, []int{tags, audits, receipts, projections})
}
