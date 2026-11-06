package graphql_test

import (
	"bytes"
	"crypto/rand"
	"log/slog"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/identity"
)

const originMutation = `mutation Write {
  provisionIdentity(input: {commandId: "880052ae-d32c-4b56-b82d-0dc711080910",
    email: "new@example.test", role: EDITOR}) { __typename ... on ProvisionDenied { code } }
}`

const provisionOrigin = "http://localhost:8080"

func TestProvisionMutationOriginPrecedesSessionLookup(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name    string
		origins []string
		cookie  bool
		allowed bool
	}{
		{name: "bearer without origin", origins: nil, cookie: false, allowed: true},
		{name: "bearer with exact origin", origins: []string{provisionOrigin}, cookie: false, allowed: true},
		{name: "cookie with exact origin", origins: []string{provisionOrigin}, cookie: true, allowed: true},
		{name: "cookie without origin", origins: nil, cookie: true, allowed: false},
		{name: "foreign bearer", origins: []string{"http://foreign.example.test"}, cookie: false, allowed: false},
		{name: "duplicate exact values", origins: []string{provisionOrigin, provisionOrigin}, cookie: false, allowed: false},
		{name: "comma separated values", origins: []string{provisionOrigin + "," + provisionOrigin},
			cookie: false, allowed: false},
		{name: "opaque origin", origins: []string{"null"}, cookie: false, allowed: false},
		{name: "empty header", origins: []string{""}, cookie: false, allowed: false},
		{name: "lookalike origin", origins: []string{provisionOrigin + "/"}, cookie: false, allowed: false},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			options, auth := viewerOptions(t, identity.Editor)
			options.Provisioning = newDeniedProvisioning(t)
			options.JobBudget = allowFixtureJob
			handler, _ := testHandler(t, options, behaviorRead)

			request := viewerRequest(t, `{"query":`+quoteGraphQL(t, originMutation)+`}`)
			for _, origin := range test.origins {
				request.Header.Add("Origin", origin)
			}

			if test.cookie {
				request.Header.Del("Authorization")
				request.Header.Set("Cookie", "ory_kratos_session="+rand.Text())
			}

			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)
			body := response.Body.String()

			if test.allowed {
				assert.Contains(t, body, `"__typename":"ProvisionDenied"`)
				assert.Contains(t, body, `"code":"FORBIDDEN"`)
				assert.EqualValues(t, 1, auth.calls.Load())

				return
			}

			assert.Contains(t, body, `"code":"ORIGIN_FORBIDDEN"`)
			assert.NotEmpty(t, response.Header().Get("X-Request-ID"))
			assert.Zero(t, auth.calls.Load())
			assert.Zero(t, auth.quotas.Load())
			require.NotContains(t, body, "foreign.example.test")
		})
	}
}

func TestOriginPolicyUsesSelectedOperation(t *testing.T) {
	t.Parallel()

	options, auth := viewerOptions(t, identity.Editor)
	options.Provisioning = newDeniedProvisioning(t)
	options.JobBudget = allowFixtureJob
	handler, reads := testHandler(t, options, behaviorRead)
	body := `{"operationName":"Read","query":` +
		quoteGraphQL(t, "query Read { publicLocales { code } } "+originMutation) + `}`
	request := viewerRequest(t, body)
	request.Header.Set("Origin", "http://foreign.example.test")

	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	assert.Contains(t, response.Body.String(), `"code":"EN_US"`)
	assert.NotContains(t, response.Body.String(), "ORIGIN_FORBIDDEN")
	assert.EqualValues(t, 1, reads.Load())
	assert.Zero(t, auth.calls.Load())
}

func TestInvalidProvisionUUIDIsRedactedClientError(t *testing.T) {
	t.Parallel()

	for _, malformed := range []string{"invalid-uuid", "zz0052ae-d32c-4b56-b82d-0dc711080910"} {
		t.Run(malformed, func(t *testing.T) {
			t.Parallel()

			options, auth := viewerOptions(t, identity.Owner)
			options.Provisioning = newDeniedProvisioning(t)
			options.JobBudget = allowFixtureJob

			var logs bytes.Buffer

			options.Logger = slog.New(slog.NewJSONHandler(&logs, nil))
			handler, _ := testHandler(t, options, behaviorRead)
			query := strings.Replace(originMutation, "880052ae-d32c-4b56-b82d-0dc711080910", malformed, 1)
			request := viewerRequest(t, `{"query":`+quoteGraphQL(t, query)+`}`)
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)
			assertClientError(t, response, "BAD_REQUEST")
			assert.NotContains(t, response.Body.String(), malformed)
			assert.Empty(t, logs.String())
			assert.Zero(t, auth.calls.Load())
		})
	}
}

func TestProvisionJobBudgetFollowsOwnerAuthentication(t *testing.T) {
	t.Parallel()

	for _, role := range []identity.Role{identity.Owner, identity.Editor} {
		t.Run(map[identity.Role]string{identity.Owner: "owner", identity.Editor: "editor"}[role], func(t *testing.T) {
			t.Parallel()

			options, auth := viewerOptions(t, role)
			options.Provisioning = newDeniedProvisioning(t)
			budgetCalls := 0
			options.JobBudget = func(peer netip.Addr, now time.Time) bool {
				budgetCalls++

				assert.Equal(t, netip.MustParseAddr("192.0.2.42"), peer)
				assert.False(t, now.IsZero())
				assert.EqualValues(t, 1, auth.calls.Load())

				return false
			}
			handler, _ := testHandler(t, options, behaviorRead)
			request := viewerRequest(t, `{"query":`+quoteGraphQL(t, originMutation)+`}`)
			request.RemoteAddr = "192.0.2.42:5020"
			request.Header.Set("X-Forwarded-For", "203.0.113.20")

			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)

			if role == identity.Editor {
				assert.Contains(t, response.Body.String(), `"code":"FORBIDDEN"`)
				assert.Zero(t, budgetCalls)

				return
			}

			assertClientError(t, response, "RATE_LIMITED")
			assert.Equal(t, 1, budgetCalls)
		})
	}
}
