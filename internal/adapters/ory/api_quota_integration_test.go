//go:build integration

package ory_test

import (
	"context"
	"crypto/rand"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type quotaObservation struct {
	mutex  sync.Mutex
	tokens map[string]int
	last   time.Time
	calls  int
}

type quotaReply struct {
	reply   fixtureReply
	err     error
	token   string
	graphql bool
}

func TestAPIProtectedRuntimeQuota(t *testing.T) {
	t.Parallel()

	fixture := startOryFixture(t)
	account := fixture.createPasswordIdentity(t)
	authenticated := fixture.loginBrowser(t, account)
	fixture.createLocalMapping(t, account)
	provider, observation := observedOry(t, fixture.publicURL)
	endpoint, _ := fixture.startAPIWithOrigin(t, provider.URL)
	start := make(chan struct{})
	completed := make(chan quotaReply, 128)

	for index := range cap(completed) {
		token := rand.Text()
		graphql := index%2 == 0
		request := quotaRequest(t, endpoint, token, graphql)

		go func() {
			<-start

			reply, err := sendFixtureRequest(request)
			completed <- quotaReply{reply: reply, err: err, token: token, graphql: graphql}
		}()
	}

	started := time.Now()

	close(start)

	graphqlRejected, gatewayRejected := 0, 0

	for range cap(completed) {
		result := <-completed
		require.NoError(t, result.err)

		rejected := assertQuotaReply(t, result, observation)
		if rejected && result.graphql {
			graphqlRejected++
		} else if rejected {
			gatewayRejected++
		}
	}

	assertCombinedQuota(t, observation, started)
	assert.Positive(t, graphqlRejected, "actual GraphQL quota must reject the mixed burst")
	assert.Positive(t, gatewayRejected, "actual gateway must reject excess requests")

	var cookie http.Cookie

	cookie.Name, cookie.Value, cookie.Path = fixtureSessionCookieName, authenticated.token, "/"
	cookie.Secure, cookie.HttpOnly, cookie.SameSite = true, true, http.SameSiteLaxMode

	require.Eventually(t, func() bool {
		reply := apiViewerReply(t, endpoint, "", &cookie)

		return strings.Contains(string(reply.body), `"role":"EDITOR"`)
	}, fixtureCleanupTimeout, fixturePollInterval, "actual private lookup did not recover after refill")
	fixture.assertSessionLogsRedacted(t, account, authenticated)
}

func assertQuotaReply(t *testing.T, result quotaReply, observation *quotaObservation) bool {
	t.Helper()

	rejected := result.reply.status == http.StatusTooManyRequests

	if result.graphql {
		require.Equal(t, http.StatusOK, result.reply.status)

		rejected = strings.Contains(string(result.reply.body), `"code":"RATE_LIMITED"`)
		if !rejected {
			assert.JSONEq(t, `{"data":{"viewer":null}}`, string(result.reply.body))
		}
	} else if !rejected {
		assert.Equal(t, http.StatusUnauthorized, result.reply.status)
	}

	observation.mutex.Lock()
	calls := observation.tokens[result.token]
	observation.mutex.Unlock()

	if rejected {
		assert.Zero(t, calls, "quota/admission rejection must not reach native Ory")
	} else {
		assert.Equal(t, 1, calls, "accepted opaque credentials must be verified by actual native Ory")
	}

	return rejected
}

func quotaRequest(t *testing.T, endpoint, token string, graphql bool) *http.Request {
	t.Helper()

	ctx, cancel := context.WithTimeout(t.Context(), fixtureCleanupTimeout)
	t.Cleanup(cancel)

	method, path, body := http.MethodGet, "/auth/sessions/whoami", ""
	if graphql {
		method, path, body = http.MethodPost, "/graphql", `{"query":"{viewer{id}}"}`
	}

	request, err := http.NewRequestWithContext(ctx, method, endpoint+path, strings.NewReader(body))
	require.NoError(t, err)
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Cookie", fixtureSessionCookieName+"="+token)

	return request
}

func observedOry(t *testing.T, origin string) (*httptest.Server, *quotaObservation) {
	t.Helper()

	target, err := url.Parse(origin)
	require.NoError(t, err)

	var transport http.Transport

	transport.ResponseHeaderTimeout = fixtureHTTPTimeout
	t.Cleanup(transport.CloseIdleConnections)

	observation := &quotaObservation{mutex: sync.Mutex{}, tokens: make(map[string]int), last: time.Time{}, calls: 0}
	proxy := httputil.NewSingleHostReverseProxy(target)
	proxy.Transport = &transport
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		cookie, err := request.Cookie(fixtureSessionCookieName)

		observation.mutex.Lock()
		observation.last = time.Now()
		observation.calls++

		if err == nil {
			observation.tokens[cookie.Value]++
		}

		observation.mutex.Unlock()

		proxy.ServeHTTP(writer, request)
	}))
	t.Cleanup(server.Close)

	return server, observation
}

func assertCombinedQuota(t *testing.T, observation *quotaObservation, started time.Time) {
	t.Helper()

	observation.mutex.Lock()
	calls, last := observation.calls, observation.last
	observation.mutex.Unlock()

	require.Positive(t, calls, "mixed burst must reach actual native Ory")

	window := last.Sub(started)
	ceiling := 20 + int(window/(5*time.Millisecond))
	assert.LessOrEqual(t, calls, ceiling, "combined native lookups exceeded one shared session bucket")
	t.Logf("mixed burst: native lookups=%d, shared ceiling=%d, upstream window=%s", calls, ceiling, window)
}
