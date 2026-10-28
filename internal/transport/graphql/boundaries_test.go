package graphql_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGraphQLVariableDepthBoundary(t *testing.T) {
	t.Parallel()

	const maximumDepth = 20

	handler, calls := testHandler(t, testOptions(t), behaviorRead)
	body := `{"query":"{publicLocales{code}}","variables":` +
		strings.Repeat(`{"x":`, maximumDepth) + "0" + strings.Repeat("}", maximumDepth) + "}"
	response := serveGraphQL(t, handler, body)
	assert.Equal(t, http.StatusOK, response.Code)
	assert.EqualValues(t, 1, calls.Load())
}

func TestGraphQLUnknownLengthBody(t *testing.T) {
	t.Parallel()

	options := testOptions(t)
	options.Limits.BodyBytes = 32
	handler, calls := testHandler(t, options, behaviorRead)
	request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/graphql",
		strings.NewReader(`{"query":"{ publicLocales { code } }"}`))
	request.Header.Set("Content-Type", "application/json")
	request.ContentLength = -1
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	assert.Equal(t, http.StatusRequestEntityTooLarge, response.Code)
	assert.EqualValues(t, 0, calls.Load())
	assertClientError(t, response, "BODY_TOO_LARGE")
}

func TestGraphQLParserPreflight(t *testing.T) {
	t.Parallel()

	for _, query := range []string{strings.Repeat("{", 40), strings.Repeat("name ", 10001)} {
		handler, calls := testHandler(t, testOptions(t), behaviorRead)
		response := serveGraphQL(t, handler, `{"query":"`+query+`"}`)
		assert.Equal(t, http.StatusBadRequest, response.Code)
		assert.EqualValues(t, 0, calls.Load())
		assertClientError(t, response, "QUERY_LIMIT")
	}
}

func TestGraphQLProductionIntrospection(t *testing.T) {
	t.Parallel()

	options := testOptions(t)
	options.Introspection = false
	handler, calls := testHandler(t, options, behaviorRead)
	response := serveGraphQL(t, handler, `{"query":"{__schema{queryType{name}}}"}`)
	assert.NotContains(t, response.Body.String(), `"name":"Query"`)
	assert.Contains(t, response.Body.String(), `"errors"`)
	assert.EqualValues(t, 0, calls.Load())
}
