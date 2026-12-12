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

const (
	nativeLinkIRI   = "HTTPS://BÜCHER.example:00443/a"
	nativeLinkURI   = "https://xn--bcher-kva.example/a"
	nativeLinkTitle = "  Назва 🌍  "
)

type nativeExternalLinkReceipt struct {
	ExternalLinkID   string `json:"externalLinkId"`
	GlobalRevisionID string `json:"globalRevisionId"`
	LocaleRevisionID string `json:"localeRevisionId"`
}

func TestExternalLinkCreationNativeGraphQL(t *testing.T) {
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
	query := nativeCreateExternalLinkQuery(authorCreateClientID, nativeLinkIRI, nativeLinkTitle)
	assertAuthorTranslationAdmission(t, browser, query)

	created := browser.reply(t, query)
	receipt := readNativeExternalLinkReceipt(t, created)
	assert.JSONEq(t, string(created.body), string(bearer.reply(t, nativeCreateExternalLinkQuery(authorCreateClientID,
		nativeLinkURI, nativeLinkTitle)).body))

	changed := nativeCreateExternalLinkQuery(authorCreateClientID, nativeLinkURI, "Changed title")
	assert.Contains(t, string(bearer.reply(t, changed).body), `"conflictCode":"COMMAND_CONFLICT"`)

	duplicate := nativeCreateExternalLinkQuery(authorCreateOtherClientID, nativeLinkIRI, "Other title")
	assert.Contains(t, string(browser.reply(t, duplicate).body), `"code":"TARGET_URL_TAKEN"`)

	invalid := nativeCreateExternalLinkQuery(authorCreateOtherClientID, "http://example.com/invalid", "Invalid")
	assert.Contains(t, string(browser.reply(t, invalid).body), `"field":"TARGET_URL"`)

	malformed := nativeCreateExternalLinkQuery("not-a-command-uuid", "https://example.com/", "Malformed")
	reply := browser.reply(t, malformed)
	assert.Contains(t, string(reply.body), `"code":"BAD_REQUEST"`)
	assert.NotContains(t, string(reply.body), "not-a-command-uuid")

	assertNativeExternalLinkCreationStorage(t, fixture, receipt)
	assert.False(t, logs.contains(session.token))
	assert.False(t, logs.contains(browserSession.token))
}

func TestExternalLinkCreationNativeGraphQLRequiresActiveMapping(t *testing.T) {
	t.Parallel()

	native := startOryFixture(t)
	editor := native.createPasswordIdentity(t)
	session := native.loginNative(t, editor)
	fixture, _ := isolateProvisionCMS(t, native)
	endpoint, _ := startProvisionAPIProcess(t, fixture)
	bearer := authorCreationHTTP{endpoint: endpoint, token: session.token, origin: "", cookies: nil}
	query := nativeCreateExternalLinkQuery(authorCreateClientID, nativeLinkIRI, nativeLinkTitle)
	assert.Contains(t, string(bearer.reply(t, query).body), `"code":"UNAUTHENTICATED"`)

	actor := insertIsolatedMapping(t, fixture, editor, identity.Editor)
	_, err := fixture.database.admin.Exec(t.Context(), "UPDATE public.cms_users SET active = false WHERE id = $1", actor)
	require.NoError(t, err)
	assert.Contains(t, string(bearer.reply(t, query).body), `"code":"UNAUTHENTICATED"`)

	_, err = fixture.database.admin.Exec(t.Context(), "UPDATE public.cms_users SET active = true WHERE id = $1", actor)
	require.NoError(t, err)
	assertNativeExternalLinkCreationStorage(t, fixture, readNativeExternalLinkReceipt(t, bearer.reply(t, query)))
}

func nativeCreateExternalLinkQuery(commandID, targetURL, title string) string {
	return fmt.Sprintf(`mutation { createExternalLink(input:{commandId:%q,targetUrl:%q,locale:UK_UA,title:%q}) {
        __typename
        ... on ExternalLinkCreated { externalLinkId globalRevisionId localeRevisionId }
        ... on ExternalLinkCreationInvalidInput { field }
        ... on ExternalLinkCreationRejected { code }
        ... on CommandConflict { conflictCode:code }
    }}`, commandID, targetURL, title)
}

func readNativeExternalLinkReceipt(t *testing.T, reply fixtureReply) nativeExternalLinkReceipt {
	t.Helper()

	var envelope struct {
		Data struct {
			Created nativeExternalLinkReceipt `json:"createExternalLink"`
		} `json:"data"`
	}

	require.NoError(t, json.Unmarshal(reply.body, &envelope))
	created := envelope.Data.Created
	require.NotEmpty(t, created.ExternalLinkID)
	require.NotEmpty(t, created.GlobalRevisionID)
	require.NotEmpty(t, created.LocaleRevisionID)

	return created
}

func assertNativeExternalLinkCreationStorage(t *testing.T, fixture *oryFixture, receipt nativeExternalLinkReceipt) {
	t.Helper()

	var target, title, code string

	err := fixture.database.admin.QueryRow(t.Context(), `SELECT
        link.target_url::text, translation.title, translation.locale
        FROM public.external_links AS link JOIN public.external_link_translations AS translation
            ON translation.external_link_id = link.id
        JOIN public.idempotency_keys AS receipt ON receipt.result_external_link_id = link.id
        JOIN public.audit_events AS audit ON audit.target_external_link_id = link.id
            AND audit.actor_id = receipt.actor_id AND audit.command_id = receipt.command_id AND audit.operation_code = 9
        WHERE link.id = $1 AND link.current_revision_id = $2 AND translation.current_revision_id = $3
            AND receipt.operation_code = 9 AND receipt.command_state = 2`,
		receipt.ExternalLinkID, receipt.GlobalRevisionID, receipt.LocaleRevisionID).
		Scan(&target, &title, &code)
	require.NoError(t, err)
	assert.Equal(t, nativeLinkURI, target)
	assert.Equal(t, nativeLinkTitle, title)
	assert.Equal(t, "uk-UA", code)
}

func TestExternalLinkCreationNativeGraphQLWithholdsFailedCommit(t *testing.T) {
	t.Parallel()

	native := startOryFixture(t)
	owner := native.createPasswordIdentity(t)
	session := native.loginNative(t, owner)
	fixture, _ := isolateProvisionCMS(t, native)
	insertIsolatedMapping(t, fixture, owner, identity.Owner)
	endpoint, _ := startProvisionAPIProcess(t, fixture)
	bearer := authorCreationHTTP{endpoint: endpoint, token: session.token, origin: "", cookies: nil}
	_, err := fixture.database.admin.Exec(t.Context(), `CREATE FUNCTION public.reject_link_graphql_receipt()
        RETURNS trigger
        LANGUAGE plpgsql AS $$ BEGIN
            RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'owned GraphQL commit failure'; END $$;
        CREATE CONSTRAINT TRIGGER reject_link_graphql_receipt AFTER INSERT OR UPDATE ON public.idempotency_keys
        DEFERRABLE INITIALLY DEFERRED FOR EACH ROW WHEN (NEW.operation_code = 9)
        EXECUTE FUNCTION public.reject_link_graphql_receipt()`)
	require.NoError(t, err)

	query := nativeCreateExternalLinkQuery(authorCreateClientID, nativeLinkIRI, nativeLinkTitle)
	reply := bearer.reply(t, query)
	assert.Contains(t, string(reply.body), `"code":"INTERNAL_ERROR"`)
	assert.NotContains(t, string(reply.body), `"externalLinkId"`)
	assert.NotContains(t, string(reply.body), "owned GraphQL commit failure")

	var count int

	err = fixture.database.admin.QueryRow(t.Context(), `SELECT
        (SELECT count(*) FROM public.external_links) +
        (SELECT count(*) FROM public.idempotency_keys WHERE operation_code = 9) +
        (SELECT count(*) FROM public.audit_events WHERE operation_code = 9)`).Scan(&count)
	require.NoError(t, err)
	assert.Zero(t, count)

	_, err = fixture.database.admin.Exec(t.Context(),
		"DROP TRIGGER reject_link_graphql_receipt ON public.idempotency_keys")
	require.NoError(t, err)
	assertNativeExternalLinkCreationStorage(t, fixture, readNativeExternalLinkReceipt(t, bearer.reply(t, query)))
}
