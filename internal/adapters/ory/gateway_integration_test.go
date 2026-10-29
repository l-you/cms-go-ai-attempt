//go:build integration

package ory_test

import (
	"context"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGatewayNativeBrowserSession(t *testing.T) {
	t.Parallel()

	fixture := startOryFixture(t)
	fixture.enableGateway(t)
	account := fixture.createPasswordIdentity(t)
	authenticated := fixture.loginBrowser(t, account)
	cookies := sessionCookies(authenticated)
	response := fixture.browserRequest(t, http.MethodGet, "/sessions/whoami", nil, cookies)
	require.Equal(t, http.StatusOK, response.status)

	denied := fixture.browserRequest(t, http.MethodGet, "/admin/identities", nil, cookies)
	assert.Equal(t, http.StatusNotFound, denied.status)
	denied = fixture.browserRequest(t, http.MethodPost, "/schemas/cms", []byte("{}"), cookies)
	assert.Equal(t, http.StatusNotFound, denied.status)

	fixture.revokeSession(t, authenticated)

	revoked := fixture.browserRequest(t, http.MethodGet, "/sessions/whoami", nil, cookies)
	require.Equal(t, http.StatusUnauthorized, revoked.status)
	fixture.assertSessionLogsRedacted(t, account, authenticated)
}

func TestGatewayNativeBrowserLogout(t *testing.T) {
	t.Parallel()

	fixture := startOryFixture(t)
	fixture.enableGateway(t)
	account := fixture.createPasswordIdentity(t)
	authenticated := fixture.loginBrowser(t, account)
	response := fixture.logoutBrowser(t, authenticated)
	require.Equal(t, http.StatusNoContent, response.status)

	deleted := false

	for _, cookie := range response.cookies {
		if cookie.Name == fixtureSessionCookieName && cookie.MaxAge < 0 {
			deleted = true
		}
	}

	assert.True(t, deleted, "browser logout must delete the actual session cookie")

	revoked := fixture.browserRequest(t, http.MethodGet, "/sessions/whoami", nil, sessionCookies(authenticated))
	require.Equal(t, http.StatusUnauthorized, revoked.status)
	fixture.assertSessionLogsRedacted(t, account, authenticated)
}

func TestGatewayNativeRequiredFlowReads(t *testing.T) {
	t.Parallel()

	fixture := startOryFixture(t)
	fixture.enableGateway(t)
	account := fixture.createPasswordIdentity(t)
	authenticated := fixture.loginBrowser(t, account)

	t.Cleanup(func() { fixture.assertSessionLogsRedacted(t, account, authenticated) })

	for _, kind := range []string{"settings", "recovery", "verification"} {
		t.Run(kind, func(t *testing.T) {
			t.Parallel()

			var cookies []*http.Cookie

			if kind == "settings" {
				cookies = sessionCookies(authenticated)
			}

			flow := fixture.browserRequest(t, http.MethodGet, "/self-service/"+kind+"/browser", nil, cookies)
			require.Equal(t, http.StatusOK, flow.status)

			flowID, _ := browserFlowValues(t, flow.body)
			cookies = append(cookies, flow.cookies...)
			response := fixture.browserRequest(t, http.MethodGet,
				"/self-service/"+kind+"/flows?id="+url.QueryEscape(flowID), nil, cookies)
			require.Equal(t, http.StatusOK, response.status)
		})
	}

	schema := fixture.browserRequest(t, http.MethodGet, "/schemas/cms", nil, nil)
	require.Equal(t, http.StatusOK, schema.status)
	absent := fixture.browserRequest(t, http.MethodGet, "/self-service/errors?id="+account.id, nil, nil)
	require.Equal(t, http.StatusNotFound, absent.status)
}

func TestGatewayNativeRejectsInvalidRequests(t *testing.T) {
	t.Parallel()

	fixture := startOryFixture(t)
	fixture.enableGateway(t)
	account := fixture.createPasswordIdentity(t)
	authenticated := fixture.loginBrowser(t, account)
	forged := fixtureSession{id: authenticated.id, token: authenticated.token + "x"}
	invalid := fixture.browserRequest(t, http.MethodGet, "/sessions/whoami", nil, sessionCookies(forged))
	require.Equal(t, http.StatusUnauthorized, invalid.status)

	oversized := fixture.browserRequest(t, http.MethodPost, "/self-service/login",
		[]byte(strings.Repeat("x", 16385)), sessionCookies(authenticated))
	require.Equal(t, http.StatusRequestEntityTooLarge, oversized.status)

	ctx, cancel := context.WithTimeout(t.Context(), fixtureHTTPTimeout)
	defer cancel()

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, fixture.publicURL+"/sessions/whoami", nil)
	require.NoError(t, err)
	request.Header.Set("Origin", "https://attacker.test")

	for _, cookie := range sessionCookies(authenticated) {
		request.AddCookie(cookie)
	}

	response, err := sendFixtureRequest(request)
	require.NoError(t, err)
	require.Equal(t, http.StatusForbidden, response.status)

	fixture.assertSessionLogsRedacted(t, account, authenticated)
}

func TestGatewayNativeFlowInitQuota(t *testing.T) {
	t.Parallel()

	fixture := startOryFixture(t)
	fixture.enableGateway(t)

	for range 10 {
		flow := fixture.browserRequest(t, http.MethodGet, "/self-service/login/browser", nil, nil)
		require.Equal(t, http.StatusOK, flow.status)

		_, csrf := browserFlowValues(t, flow.body)
		exposed := fixture.logs.contains(csrf)
		assert.False(t, exposed, "native flow tokens must not enter provider logs")
	}

	rejected := fixture.browserRequest(t, http.MethodGet, "/self-service/login/browser", nil, nil)
	require.Equal(t, http.StatusTooManyRequests, rejected.status)
}
