//go:build integration

package ory_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/identity"
)

const authorCreateClientID = "880052ae-d32c-4b56-b82d-0dc711080914"
const authorCreateOtherClientID = "880052ae-d32c-4b56-b82d-0dc711080915"
const fixtureAuthorOrigin = fixtureBrowserScheme + "://" + fixtureBrowserHost

func TestAuthorCreateNativeGraphQL(t *testing.T) {
	t.Parallel()

	native := startOryFixture(t)
	editor := native.createPasswordIdentity(t)
	nativeSession := native.loginNative(t, editor)
	browserSession := native.loginBrowser(t, editor)
	fixture, _ := isolateProvisionCMS(t, native)
	actor := insertIsolatedMapping(t, fixture, editor, identity.Editor)
	endpoint, logs := startProvisionAPIProcess(t, fixture)

	anonymous := authorCreationHTTP{endpoint: endpoint, origin: fixtureAuthorOrigin, token: "", cookies: nil}
	query := nativeAuthorCreateQuery(actor, authorCreateClientID, "Ada Example", "Ada")
	reply := anonymous.reply(t, query)
	assert.Contains(t, string(reply.body), `"code":"UNAUTHENTICATED"`)

	browser := anonymous
	browser.cookies = sessionCookies(browserSession)
	foreign := browser
	foreign.origin = "https://foreign.example.test"
	reply = foreign.reply(t, query)
	assert.Contains(t, string(reply.body), `"code":"ORIGIN_FORBIDDEN"`)
	assertNativeAuthorCounts(t, fixture, 0)

	created := browser.reply(t, query)
	receipt := readNativeAuthorReceipt(t, created)
	bearer := authorCreationHTTP{endpoint: endpoint, token: nativeSession.token, origin: "", cookies: nil}
	replay := bearer.reply(t, nativeAuthorCreateQuery(actor, authorCreateClientID, "ada-example", "Ada"))
	assert.JSONEq(t, string(created.body), string(replay.body))

	assertAuthorCreateRejections(t, browser, bearer, actor, receipt.AuthorID)
	assertNativeAuthorCounts(t, fixture, 1)

	var projected bool

	err := fixture.database.admin.QueryRow(t.Context(), `SELECT EXISTS (
        SELECT 1 FROM public.search_documents
        WHERE subject_id = $1 AND author_global_revision_id = $2 AND author_locale_revision_id = $3
    )`, receipt.AuthorID, receipt.GlobalRevisionID, receipt.LocaleRevisionID).Scan(&projected)
	require.NoError(t, err)
	assert.True(t, projected)
	assert.False(t, logs.contains(nativeSession.token))
	assert.False(t, logs.contains(browserSession.token))
}

func assertAuthorCreateRejections(t *testing.T, browser, bearer authorCreationHTTP, actor, unknownAvatar string) {
	t.Helper()

	conflict := bearer.reply(t, nativeAuthorCreateQuery(actor, authorCreateClientID, "other", "Ada"))
	assert.Contains(t, string(conflict.body), `"conflictCode":"COMMAND_CONFLICT"`)
	duplicate := browser.reply(t, nativeAuthorCreateQuery(actor, authorCreateOtherClientID, "ada-example", "Ada"))
	assert.Contains(t, string(duplicate.body), `"code":"SLUG_TAKEN"`)

	invalidName := strings.Repeat("ї", 33)
	invalid := browser.reply(t, nativeAuthorCreateQuery(actor, authorCreateOtherClientID, "other", invalidName))
	assert.Contains(t, string(invalid.body), `"field":"NAME"`)

	avatarQuery := nativeAuthorCreateQuery(actor, authorCreateOtherClientID, "with-avatar", "Ada")
	avatarQuery = strings.Replace(avatarQuery, "locale:EN_US", fmt.Sprintf("avatarId:%q, locale:EN_US", unknownAvatar), 1)
	unavailable := browser.reply(t, avatarQuery)
	assert.Contains(t, string(unavailable.body), `"code":"REFERENCE_UNAVAILABLE"`)
}

type authorCreationHTTP struct {
	endpoint string
	token    string
	origin   string
	cookies  []*http.Cookie
}

func (fixture authorCreationHTTP) reply(t *testing.T, query string) fixtureReply {
	t.Helper()

	reply, err := fixture.exchange(t.Context(), query)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, reply.status, "GraphQL response must execute: %s", reply.body)

	return reply
}

func (fixture authorCreationHTTP) exchange(parent context.Context, query string) (fixtureReply, error) {
	body, err := json.Marshal(struct {
		Query string `json:"query"`
	}{Query: query})
	if err != nil {
		return fixtureReply{}, fmt.Errorf("encode GraphQL fixture: %w", err)
	}

	ctx, cancel := context.WithTimeout(parent, fixtureHTTPTimeout)
	defer cancel()

	request, err := http.NewRequestWithContext(ctx, http.MethodPost, fixture.endpoint+"/graphql",
		bytes.NewReader(body))
	if err != nil {
		return fixtureReply{}, fmt.Errorf("create GraphQL fixture request: %w", err)
	}

	request.Header.Set("Content-Type", "application/json")

	if fixture.origin != "" {
		request.Header.Set("Origin", fixture.origin)
	}

	if fixture.token != "" {
		request.Header.Set("Authorization", "Bearer "+fixture.token)
	}

	for _, cookie := range fixture.cookies {
		request.AddCookie(cookie)
	}

	return sendFixtureRequest(request)
}

func nativeAuthorCreateQuery(actor, command, slug, name string) string {
	return fmt.Sprintf(`mutation {
        createAuthor(input: {commandId:%q, userId:%q, slug:%q, locale:EN_US, name:%q}) {
            __typename
            ... on AuthorCreated { authorId globalRevisionId localeRevisionId }
            ... on AuthorCreationRejected { code }
            ... on AuthorCreationInvalidInput { field }
            ... on CommandConflict { conflictCode: code }
        }
    }`, command, actor, slug, name)
}

type nativeAuthorReceipt struct {
	AuthorID         string `json:"authorId"`
	GlobalRevisionID string `json:"globalRevisionId"`
	LocaleRevisionID string `json:"localeRevisionId"`
}

func readNativeAuthorReceipt(t *testing.T, reply fixtureReply) nativeAuthorReceipt {
	t.Helper()

	var envelope struct {
		Data struct {
			CreateAuthor nativeAuthorReceipt `json:"createAuthor"`
		} `json:"data"`
	}

	require.NoError(t, json.Unmarshal(reply.body, &envelope))
	result := envelope.Data.CreateAuthor

	for _, value := range []string{result.AuthorID, result.GlobalRevisionID, result.LocaleRevisionID} {
		parsed, err := identifier.Parse(value)
		require.NoError(t, err, "createAuthor must return typed IDs: %s", reply.body)
		require.True(t, parsed.IsV7())
	}

	return result
}

func assertNativeAuthorCounts(t *testing.T, fixture *oryFixture, expected int) {
	t.Helper()

	var authors, keys, audits, documents int

	err := fixture.database.admin.QueryRow(t.Context(), `SELECT
        (SELECT count(*) FROM public.authors),
        (SELECT count(*) FROM public.idempotency_keys WHERE operation_code = 4),
        (SELECT count(*) FROM public.audit_events WHERE operation_code = 4),
        (SELECT count(*) FROM public.search_documents)`).Scan(&authors, &keys, &audits, &documents)
	require.NoError(t, err)
	assert.Equal(t, []int{expected, expected, expected, expected}, []int{authors, keys, audits, documents})
}
