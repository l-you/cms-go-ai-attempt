package graphql_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/transport/graphql"
)

const complexityLimitCode = "COMPLEXITY_LIMIT"

func TestGraphQLLimits(t *testing.T) {
	t.Parallel()

	const (
		query      = `{"query":"{ publicLocales { code } }"}`
		badRequest = "BAD_REQUEST"
		queryLimit = "QUERY_LIMIT"
	)

	tests := []struct {
		name      string
		body      string
		code      string
		configure func(options *graphql.Options)
	}{
		{name: "batch", body: "[" + query + "]", code: badRequest, configure: nil},
		{name: "malformed", body: `{"query":"secret`, code: badRequest, configure: nil},
		{name: "trailing document", body: query + "{}", code: badRequest, configure: nil},
		{name: "empty query", body: `{}`, code: badRequest, configure: nil},
		{name: "duplicate query", body: `{"query":"secret","query":"{publicLocales{code}}"}`,
			code: badRequest, configure: nil},
		{name: "body", body: query + strings.Repeat(" ", 100), code: "BODY_TOO_LARGE",
			configure: func(options *graphql.Options) { options.Limits.BodyBytes = 64 }},
		{name: "depth", body: query, code: queryLimit,
			configure: func(options *graphql.Options) { options.Limits.Depth = 1 }},
		{name: "aliases", body: `{"query":"{ a:publicLocales { code } b:publicLocales { code } }"}`,
			code: queryLimit, configure: func(options *graphql.Options) { options.Limits.Aliases = 1 }},
		{name: "roots", body: `{"query":"{ a:publicLocales { code } b:publicLocales { code } }"}`,
			code: queryLimit, configure: func(options *graphql.Options) { options.Limits.RootFields = 1 }},
		{name: "weighted complexity", body: query, code: complexityLimitCode,
			configure: func(options *graphql.Options) { options.Limits.Complexity = 8 }},
		{name: "weighted author history",
			body: `{"query":"{adminAuthorHistory(scope:{id:\"019a0000-0000-7000-8000-000000000001\"},first:20){` +
				`entries{head{version}action}hasNextPage}}"}`,
			code:      complexityLimitCode,
			configure: func(options *graphql.Options) { options.Limits.Complexity = 60 }},
		{name: "weighted author index",
			body:      `{"query":"{adminAuthors(locale:EN_US){entries{id slug name}hasNextPage}}"}`,
			code:      complexityLimitCode,
			configure: func(options *graphql.Options) { options.Limits.Complexity = 60 }},
		{name: "variables", body: `{"query":"{ publicLocales { code } }","variables":` +
			strings.Repeat(`{"x":`, 21) + "0" + strings.Repeat("}", 21) + "}",
			code: "VARIABLE_DEPTH_LIMIT", configure: nil},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			options := testOptions(t)
			if test.configure != nil {
				test.configure(&options)
			}

			handler, calls := testHandler(t, options, behaviorRead)
			response := serveGraphQL(t, handler, test.body)

			if test.code == "BODY_TOO_LARGE" {
				assert.Equal(t, http.StatusRequestEntityTooLarge, response.Code)
			} else {
				assert.Equal(t, http.StatusBadRequest, response.Code)
			}

			assert.EqualValues(t, 0, calls.Load(), "budget rejection must precede application/SQL")
			assert.NotContains(t, response.Body.String(), "secret")
			assertClientError(t, response, test.code)
		})
	}
}

func TestGraphQLLimitBoundary(t *testing.T) {
	t.Parallel()

	options := testOptions(t)
	options.Limits.Complexity = 9
	options.Limits.Depth = 2
	options.Limits.Aliases = 1
	options.Limits.RootFields = 1
	handler, calls := testHandler(t, options, behaviorRead)
	response := serveGraphQL(t, handler, `{"query":"{ a:publicLocales { code } }"}`)
	assert.Equal(t, http.StatusOK, response.Code)
	assert.EqualValues(t, 1, calls.Load())
	assert.Contains(t, response.Body.String(), `"code":"EN_US"`)
}

func TestGraphQLFragmentBudgets(t *testing.T) {
	t.Parallel()

	handler, calls := testHandler(t, testOptions(t), behaviorRead)
	body := `{"query":"{ ...Root } fragment Root on Query { ` +
		`publicLocales { ...Fields } } fragment Fields on LocaleDefinition { code }"}`
	response := serveGraphQL(t, handler, body)
	assert.Equal(t, http.StatusOK, response.Code)
	assert.EqualValues(t, 1, calls.Load())
}

func serveGraphQL(t *testing.T, handler http.Handler, body string) *httptest.ResponseRecorder {
	t.Helper()

	request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/graphql", strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-Request-ID", "untrusted-secret")

	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	return response
}

func assertClientError(t *testing.T, response *httptest.ResponseRecorder, code string) {
	t.Helper()

	var decoded struct {
		Errors []struct {
			Message    string `json:"message"`
			Extensions struct {
				Code      string `json:"code"`
				RequestID string `json:"requestId"`
			} `json:"extensions"`
		} `json:"errors"`
	}

	require.NoError(t, json.Unmarshal(response.Body.Bytes(), &decoded))
	require.NotEmpty(t, decoded.Errors)
	assert.Equal(t, code, decoded.Errors[0].Extensions.Code)
	assert.NotEmpty(t, decoded.Errors[0].Extensions.RequestID)
	assert.Equal(t, response.Header().Get("X-Request-ID"), decoded.Errors[0].Extensions.RequestID)
	assert.NotContains(t, response.Body.String(), "secret")
}
