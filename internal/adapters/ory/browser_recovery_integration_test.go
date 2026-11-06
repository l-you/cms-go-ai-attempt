//go:build integration

package ory_test

import (
	"encoding/json"
	"net/http"
	"net/url"
	"regexp"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/identifier"
)

const fixtureBrowserHost = "cms.example.test"
const fixtureBrowserScheme = "https"
const fixtureRecoveryMethod = "code"

var recoveryDigits = regexp.MustCompile(`\b[0-9]{6}\b`)

func TestProvisionedIdentityBrowserRecoveryThroughAPI(t *testing.T) {
	t.Parallel()

	fixture, endpoint, account, localID := provisionRecoveryIdentity(t)
	connection := legacyCredentialDatabase(t, fixture)
	assertStoredPasswordCount(t, connection, account.id, 0)

	browser := *fixture
	browser.publicURL = endpoint + "/auth"
	challenge := sendBrowserRecovery(t, &browser, connection, account.email)

	var body string

	err := connection.QueryRow(t.Context(),
		"SELECT body FROM courier_messages WHERE recipient = $1 ORDER BY created_at DESC LIMIT 1",
		account.email).Scan(&body)
	require.NoError(t, err)

	code := recoveryDigits.FindString(body)
	require.NotEmpty(t, code, "Kratos must queue a recovery code for the synthetic recipient")

	settings, cookies := redeemBrowserRecovery(t, &browser, challenge, code)
	setBrowserRecoveryPassword(t, &browser, settings, account.password, cookies)
	assertStoredPasswordCount(t, connection, account.id, 1)
	authenticated := browser.loginBrowser(t, account)
	viewer := apiViewerReply(t, endpoint, "", sessionCookies(authenticated)...)
	assert.Contains(t, string(viewer.body), localID)
	assert.Contains(t, string(viewer.body), `"role":"EDITOR"`)

	revoked := browser.logoutBrowser(t, authenticated)
	require.Equal(t, http.StatusNoContent, revoked.status)
	afterLogout := apiViewerReply(t, endpoint, "", sessionCookies(authenticated)...)
	assert.JSONEq(t, `{"data":{"viewer":null,"again":null}}`, string(afterLogout.body))

	for _, value := range []string{code, account.password, authenticated.token} {
		assert.False(t, fixture.logs.contains(value), "recovery secrets must stay out of provider logs")
	}
}

type browserRecovery struct {
	action  string
	csrf    string
	cookies []*http.Cookie
}

type browserRecoveryInput struct {
	Method string `json:"method"`
	CSRF   string `json:"csrf_token"`
	Email  string `json:"email,omitempty"`
	Code   string `json:"code,omitempty"`
}

func sendBrowserRecovery(
	t *testing.T, browser *oryFixture, connection *pgx.Conn, email string,
) browserRecovery {
	t.Helper()

	initial := browser.browserRequest(t, http.MethodGet, "/self-service/recovery/browser", nil, nil)
	require.Equal(t, http.StatusOK, initial.status)
	assertBrowserCookieScope(t, initial.cookies)
	flow, csrf := browserFlowValues(t, initial.body)
	body, err := json.Marshal(browserRecoveryInput{Method: fixtureRecoveryMethod, CSRF: csrf, Email: email, Code: ""})
	require.NoError(t, err)
	address := recoveryFormAction(t, initial.body, "/self-service/recovery", flow)
	missingCookie := browser.browserRequest(t, http.MethodPost, address, body, nil)
	require.Equal(t, http.StatusForbidden, missingCookie.status)
	assertQueuedRecoveryCount(t, connection, email, 0)
	sent := browser.browserRequest(t, http.MethodPost, address, body, initial.cookies)
	require.Equal(t, http.StatusOK, sent.status)
	assertQueuedRecoveryCount(t, connection, email, 1)
	sentFlow, sentCSRF := browserFlowValues(t, sent.body)

	action := recoveryFormAction(t, sent.body, "/self-service/recovery", sentFlow)
	assertRecoveryValuesRedacted(t, browser, initial.cookies, csrf, sentCSRF)

	return browserRecovery{action: action, csrf: sentCSRF, cookies: initial.cookies}
}

func redeemBrowserRecovery(
	t *testing.T, browser *oryFixture, challenge browserRecovery, code string,
) (string, []*http.Cookie) {
	t.Helper()

	body, err := json.Marshal(browserRecoveryInput{
		Method: fixtureRecoveryMethod, CSRF: challenge.csrf, Email: "", Code: code,
	})
	require.NoError(t, err)
	recovered := browser.browserRequest(t, http.MethodPost, challenge.action, body, challenge.cookies)
	require.Equal(t, http.StatusUnprocessableEntity, recovered.status)

	flow := browserSettingsFlow(t, recovered.body)

	hasSession := false

	for _, cookie := range recovered.cookies {
		if cookie.Name == fixtureSessionCookieName {
			hasSession = cookie.Value != "" && cookie.Secure && cookie.HttpOnly && cookie.Path == "/"
		}
	}

	require.True(t, hasSession, "recovery must issue a scoped browser session")
	assertRecoveryValuesRedacted(t, browser, recovered.cookies)

	return flow, recovered.cookies
}

func browserSettingsFlow(t *testing.T, body []byte) string {
	t.Helper()

	var redirect struct {
		Target string `json:"redirect_browser_to"`
	}

	require.NoError(t, json.Unmarshal(body, &redirect))
	target, err := url.Parse(redirect.Target)
	parsed := err == nil
	require.True(t, parsed, "Kratos must supply a parseable settings redirect")

	allowed := target.Scheme == fixtureBrowserScheme && target.Host == fixtureBrowserHost &&
		target.Path == "/admin/account" && target.User == nil && target.Fragment == "" && target.RawPath == ""
	require.True(t, allowed, "settings redirect must stay on the admin origin")

	flow := exactRecoveryFlow(t, target.RawQuery)
	_, err = identifier.Parse(flow)
	require.NoError(t, err)

	return flow
}

func setBrowserRecoveryPassword(
	t *testing.T, browser *oryFixture, flow, password string, cookies []*http.Cookie,
) {
	t.Helper()

	settings := browser.browserRequest(t, http.MethodGet, "/self-service/settings/flows?id="+url.QueryEscape(flow),
		nil, cookies)
	require.Equal(t, http.StatusOK, settings.status)
	settingsFlow, csrf := browserFlowValues(t, settings.body)
	require.Equal(t, flow, settingsFlow)

	encoded, err := json.Marshal(struct {
		Method   string `json:"method"`
		Password string `json:"password"`
		CSRF     string `json:"csrf_token"`
	}{Method: fixturePasswordMethod, Password: password, CSRF: csrf})
	require.NoError(t, err)
	action := recoveryFormAction(t, settings.body, "/self-service/settings", flow)
	updated := browser.browserRequest(t, http.MethodPost, action,
		encoded, cookies)
	require.Equal(t, http.StatusOK, updated.status)
	assertRecoveryValuesRedacted(t, browser, updated.cookies, csrf)
}

func recoveryFormAction(t *testing.T, body []byte, expectedPath, flow string) string {
	t.Helper()

	var response struct {
		UI struct {
			Action string `json:"action"`
			Method string `json:"method"`
		} `json:"ui"`
	}

	require.NoError(t, json.Unmarshal(body, &response))
	require.Equal(t, http.MethodPost, response.UI.Method)
	target, err := url.Parse(response.UI.Action)
	parsed := err == nil
	require.True(t, parsed, "Kratos action must parse")

	returnedFlow := exactRecoveryFlow(t, target.RawQuery)
	valid := target.Scheme == fixtureBrowserScheme && target.Host == fixtureBrowserHost &&
		target.Path == "/auth"+expectedPath && target.RawPath == "" && target.Fragment == "" &&
		target.User == nil && returnedFlow == flow
	require.True(t, valid, "Kratos action must identify the exact same-origin flow")

	return expectedPath + "?flow=" + url.QueryEscape(flow)
}

func exactRecoveryFlow(t *testing.T, raw string) string {
	t.Helper()

	query, err := url.ParseQuery(raw)
	exact := err == nil && len(query) == 1 && len(query["flow"]) == 1
	require.True(t, exact, "Kratos must return exactly one well-formed flow query parameter")

	return query.Get("flow")
}

func assertQueuedRecoveryCount(t *testing.T, connection *pgx.Conn, email string, expected int) {
	t.Helper()

	var count int

	err := connection.QueryRow(t.Context(),
		"SELECT count(*) FROM courier_messages WHERE recipient = $1", email).Scan(&count)
	require.NoError(t, err)
	require.Equal(t, expected, count)
}

func assertRecoveryValuesRedacted(t *testing.T, browser *oryFixture, cookies []*http.Cookie, values ...string) {
	t.Helper()

	assert.Less(t, browser.logs.size(), fixtureLogLimit)

	for _, value := range values {
		assert.False(t, browser.logs.contains(value), "recovery values must stay out of provider logs")
	}

	for _, cookie := range cookies {
		if cookie.Value != "" {
			assert.False(t, browser.logs.contains(cookie.Value), "recovery cookies must stay out of provider logs")
		}
	}
}
