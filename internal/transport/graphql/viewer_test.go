package graphql_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/RevoTale/cms-go/internal/core/identity"
	"github.com/RevoTale/cms-go/internal/transport/graphql"
)

const viewerBody = `{"query":"{first:viewer{id role} second:viewer{id role} publicLocales{code}}"}`

func TestGraphQLViewerUsesLocalRolesAndCoalescesAliases(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		role identity.Role
		wire string
	}{
		{role: identity.Owner, wire: "OWNER"}, {role: identity.Editor, wire: "EDITOR"},
	} {
		options, fixture := viewerOptions(t, test.role)
		handler, publicCalls := testHandler(t, options, behaviorRead)
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, viewerRequest(t, viewerBody))

		assert.Equal(t, http.StatusOK, response.Code)
		assert.NotContains(t, response.Body.String(), `"errors"`)
		assert.Contains(t, response.Body.String(), `"id":"`+fixture.user.ID().String()+`"`)
		assert.Contains(t, response.Body.String(), `"role":"`+test.wire+`"`)
		assert.Contains(t, response.Body.String(), `"code":"EN_US"`)
		assert.EqualValues(t, 1, fixture.calls.Load())
		assert.EqualValues(t, 1, fixture.lookups.Load())
		assert.EqualValues(t, 1, fixture.quotas.Load())
		assert.EqualValues(t, 1, publicCalls.Load())
		assert.True(t, fixture.bounded.Load())
		assert.Equal(t, "no-store", response.Header().Get("Cache-Control"))
	}
}

func TestGraphQLViewerAnonymousAndAmbiguousInputIsAbsentData(t *testing.T) {
	t.Parallel()

	options, fixture := viewerOptions(t, identity.Editor)
	fixture.permitted = false
	handler, _ := testHandler(t, options, behaviorRead)
	response := serveGraphQL(t, handler, `{"query":"{viewer{id role}}"}`)
	assert.Equal(t, http.StatusOK, response.Code)
	assert.JSONEq(t, `{"data":{"viewer":null}}`, response.Body.String())
	assert.Zero(t, fixture.quotas.Load())
	assert.Zero(t, fixture.calls.Load())

	request := viewerRequest(t, `{"query":"{viewer{id role}}"}`)
	request.Header.Set("Cookie", "ory_kratos_session=opaque-cookie")

	response = httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	assert.JSONEq(t, `{"data":{"viewer":null}}`, response.Body.String())
	assert.Zero(t, fixture.calls.Load())
}

func TestGraphQLViewerOutageAndQuotaRetainPublicData(t *testing.T) {
	t.Parallel()

	for _, denied := range []bool{true, false} {
		options, fixture := viewerOptions(t, identity.Editor)
		if denied {
			fixture.permitted = false
		} else {
			fixture.failure = fixtureFailureError{}
		}

		handler, publicCalls := testHandler(t, options, behaviorRead)
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, viewerRequest(t, viewerBody))

		code := "AUTH_UNAVAILABLE"
		if denied {
			code = "RATE_LIMITED"
		}

		assert.Equal(t, http.StatusOK, response.Code)
		assertClientError(t, response, code)
		assert.Contains(t, response.Body.String(), `"code":"EN_US"`)
		assert.EqualValues(t, 1, publicCalls.Load())
		assert.Zero(t, fixture.lookups.Load())

		if denied {
			assert.Zero(t, fixture.calls.Load())
		}
	}
}

func TestGraphQLPublicOrSkippedViewerNeedsNoAuthentication(t *testing.T) {
	t.Parallel()

	options, fixture := viewerOptions(t, identity.Editor)
	handler, publicCalls := testHandler(t, options, behaviorRead)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, viewerRequest(t, `{"query":"{viewer @skip(if:true){id} publicLocales{code}}"}`))
	assert.Equal(t, http.StatusOK, response.Code)
	assert.NotContains(t, response.Body.String(), `"errors"`)
	assert.EqualValues(t, 1, publicCalls.Load())
	assert.Zero(t, fixture.calls.Load())
	assert.Zero(t, fixture.quotas.Load())
}

func TestGraphQLViewerBudgetsPrecedeAuthentication(t *testing.T) {
	t.Parallel()

	const (
		queryLimit   = "QUERY_LIMIT"
		bodyTooLarge = "BODY_TOO_LARGE"
	)

	tests := []struct {
		name      string
		code      string
		status    int
		configure func(*graphql.Options)
	}{
		{name: "body", code: bodyTooLarge, status: http.StatusRequestEntityTooLarge,
			configure: func(options *graphql.Options) { options.Limits.BodyBytes = 16 }},
		{name: "depth", code: queryLimit, status: http.StatusBadRequest,
			configure: func(options *graphql.Options) { options.Limits.Depth = 1 }},
		{name: "aliases", code: queryLimit, status: http.StatusBadRequest,
			configure: func(options *graphql.Options) { options.Limits.Aliases = 1 }},
		{name: "roots", code: queryLimit, status: http.StatusBadRequest,
			configure: func(options *graphql.Options) { options.Limits.RootFields = 1 }},
		{name: "complexity", code: complexityLimitCode, status: http.StatusBadRequest,
			configure: func(options *graphql.Options) { options.Limits.Complexity = 1 }},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			options, fixture := viewerOptions(t, identity.Editor)
			test.configure(&options)
			handler, publicCalls := testHandler(t, options, behaviorRead)
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, viewerRequest(t, viewerBody))
			assert.Equal(t, test.status, response.Code)
			assertClientError(t, response, test.code)
			assert.Zero(t, fixture.calls.Load())
			assert.Zero(t, fixture.lookups.Load())
			assert.Zero(t, fixture.quotas.Load())
			assert.Zero(t, publicCalls.Load())
		})
	}
}
