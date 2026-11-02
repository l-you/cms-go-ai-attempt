//go:build integration

package ory_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAPIProtectedSignedCookieAndCoalescing(t *testing.T) {
	t.Parallel()

	fixture := startOryFixture(t)
	account := fixture.createPasswordIdentity(t)
	authenticated := fixture.loginBrowser(t, account)
	userID := fixture.createLocalMapping(t, account)
	upstream, calls := countingOry(t, fixture.publicURL)
	endpoint, _ := fixture.startAPIWithOrigin(t, upstream.URL)

	var cookie http.Cookie

	cookie.Name, cookie.Value, cookie.Path = fixtureSessionCookieName, authenticated.token, "/"
	cookie.Secure, cookie.HttpOnly, cookie.SameSite = true, true, http.SameSiteLaxMode
	expected := fmt.Sprintf(`{"data":{"viewer":{"id":%q,"role":"EDITOR"},"again":{"id":%q,"role":"EDITOR"}}}`,
		userID, userID)
	assert.JSONEq(t, expected, string(apiViewerReply(t, endpoint, "", &cookie).body))
	assert.EqualValues(t, 1, calls.Load(), "viewer aliases must share one actual whoami request")

	cookie.Value += "x"
	assert.JSONEq(t, `{"data":{"viewer":null,"again":null}}`,
		string(apiViewerReply(t, endpoint, "", &cookie).body))
	assert.EqualValues(t, 2, calls.Load())

	fixture.revokeSession(t, authenticated)
	cookie.Value = authenticated.token
	assert.JSONEq(t, `{"data":{"viewer":null,"again":null}}`,
		string(apiViewerReply(t, endpoint, "", &cookie).body))
	assert.EqualValues(t, 3, calls.Load())
	fixture.assertSessionLogsRedacted(t, account, authenticated)
}

func TestAPIProtectedBudgetsBeforeNativeLookup(t *testing.T) {
	t.Parallel()

	fixture := startOryFixture(t)
	account := fixture.createPasswordIdentity(t)
	authenticated := fixture.loginNative(t, account)
	fixture.createLocalMapping(t, account)
	upstream, calls := countingOry(t, fixture.publicURL)
	endpoint, _ := fixture.startAPIWithOrigin(t, upstream.URL)

	reply := apiGraphQLReply(t, endpoint, authenticated.token,
		`{"query":"{viewer @skip(if:true){id} publicLocales{code}}"}`)
	require.Equal(t, http.StatusOK, reply.status)
	assert.NotContains(t, string(reply.body), `"errors"`)
	assert.Contains(t, string(reply.body), `"code":"EN_US"`)
	assert.Zero(t, calls.Load())

	aliases := strings.Builder{}
	aliases.WriteString(`{"query":"{`)

	for index := range 21 {
		fmt.Fprintf(&aliases, "v%d:viewer{id} ", index)
	}

	aliases.WriteString(`}"}`)
	reply = apiGraphQLReply(t, endpoint, authenticated.token, aliases.String())
	assert.Equal(t, http.StatusBadRequest, reply.status)
	assert.Contains(t, string(reply.body), `"code":"QUERY_LIMIT"`)
	assert.Zero(t, calls.Load())

	body := `{"query":"{viewer{id}}","variables":{"unused":"` + strings.Repeat("x", 256*1024) + `"}}`
	reply = apiGraphQLReply(t, endpoint, authenticated.token, body)
	assert.Equal(t, http.StatusRequestEntityTooLarge, reply.status)
	assert.Contains(t, string(reply.body), `"code":"BODY_TOO_LARGE"`)
	assert.Zero(t, calls.Load())

	reply = apiViewerReply(t, endpoint, authenticated.token)
	assert.NotContains(t, string(reply.body), `"errors"`)
	assert.Contains(t, string(reply.body), `"role":"EDITOR"`)
	assert.EqualValues(t, 1, calls.Load(), "valid lookup proves the counting hop reaches real Ory")
	fixture.assertSessionLogsRedacted(t, account, authenticated)
}

func countingOry(t *testing.T, origin string) (*httptest.Server, *atomic.Uint64) {
	t.Helper()

	target, err := url.Parse(origin)
	require.NoError(t, err)

	var transport http.Transport

	transport.ResponseHeaderTimeout = fixtureHTTPTimeout
	t.Cleanup(transport.CloseIdleConnections)

	proxy := httputil.NewSingleHostReverseProxy(target)
	proxy.Transport = &transport
	calls := &atomic.Uint64{}
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		calls.Add(1)
		proxy.ServeHTTP(writer, request)
	}))
	t.Cleanup(server.Close)

	return server, calls
}
