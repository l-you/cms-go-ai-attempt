//go:build integration

package ory_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/transport/authproxy"
)

func (fixture *oryFixture) enableGateway(t *testing.T) {
	t.Helper()

	endpoint, err := authproxy.NewHandler(authproxy.Options{
		UpstreamOrigin: fixture.publicURL, PublicOrigin: "https://cms.example.test", Timeout: 5 * time.Second,
	})
	require.NoError(t, err)
	t.Cleanup(endpoint.CloseIdleConnections)

	gateway := httptest.NewServer(endpoint)
	t.Cleanup(gateway.Close)

	fixture.publicURL = gateway.URL + "/auth"
}

func sessionCookies(session fixtureSession) []*http.Cookie {
	var cookie http.Cookie

	cookie.Name, cookie.Value = fixtureSessionCookieName, session.token
	cookie.Path, cookie.Secure, cookie.HttpOnly, cookie.SameSite = "/", true, true, http.SameSiteLaxMode

	return []*http.Cookie{&cookie}
}

func (fixture *oryFixture) logoutBrowser(t *testing.T, session fixtureSession) fixtureReply {
	t.Helper()

	response := fixture.browserRequest(t, http.MethodGet, "/self-service/logout/browser", nil, sessionCookies(session))
	require.Equal(t, http.StatusOK, response.status)

	var flow struct {
		URL   string `json:"logout_url"`
		Token string `json:"logout_token"`
	}

	require.NoError(t, json.Unmarshal(response.body, &flow))

	present := flow.Token != ""
	require.True(t, present, "browser logout must issue an actual nonce")

	target, parseErr := url.Parse(flow.URL)
	validURL := parseErr == nil
	require.True(t, validURL, "logout URL must parse without exposing its nonce")

	validTarget := target.Scheme == fixtureBrowserScheme && target.Host == fixtureBrowserHost &&
		target.Path == "/auth/self-service/logout" && target.User == nil
	require.True(t, validTarget, "logout destination must match the configured public boundary")

	values, queryErr := url.ParseQuery(target.RawQuery)
	validQuery := queryErr == nil
	require.True(t, validQuery, "logout query must parse without exposing its nonce")

	sameNonce := values.Get("token") == flow.Token
	require.True(t, sameNonce, "logout URL must contain the same issued nonce")

	query := url.Values{"token": {flow.Token}}
	result := fixture.browserRequest(t, http.MethodGet,
		"/self-service/logout?"+query.Encode(), nil, sessionCookies(session))
	exposed := fixture.logs.contains(flow.Token)
	assert.False(t, exposed, "provider logs must redact logout nonces")

	return result
}
