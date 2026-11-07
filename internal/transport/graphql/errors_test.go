package graphql_test

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/transport/graphql"
)

func TestGraphQLErrorRedaction(t *testing.T) {
	t.Parallel()

	for _, behavior := range []storeBehavior{behaviorError, behaviorPanic} {
		options := testOptions(t)

		var logs bytes.Buffer

		options.Logger = slog.New(slog.NewJSONHandler(&logs, nil))
		handler, calls := testHandler(t, options, behavior)
		response := serveGraphQL(t, handler, `{"query":"{ publicLocales { code } }"}`)
		assert.EqualValues(t, 1, calls.Load())
		assertClientError(t, response, "INTERNAL_ERROR")
		assert.NotContains(t, logs.String(), "secret")
		assert.Contains(t, logs.String(), response.Header().Get("X-Request-ID"))
	}
}

func TestGraphQLReadDeadline(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		options := testOptions(t)
		options.Limits.ReadTimeout = time.Millisecond
		handler, calls := testHandler(t, options, behaviorWait)
		response := serveGraphQL(t, handler, `{"query":"{ publicLocales { code } }"}`)
		assert.EqualValues(t, 1, calls.Load())
		assertClientError(t, response, "REQUEST_TIMEOUT")
	})
}

func TestGraphQLUnsupportedMethod(t *testing.T) {
	t.Parallel()

	handler, calls := testHandler(t, testOptions(t), behaviorRead)
	request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/graphql", nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	assert.Equal(t, http.StatusMethodNotAllowed, response.Code)
	assert.EqualValues(t, 0, calls.Load())
	assertClientError(t, response, "METHOD_NOT_ALLOWED")
}

func TestGraphQLInvalidOptions(t *testing.T) {
	t.Parallel()

	options := testOptions(t)
	options.Limits.Depth = 0
	_, err := graphql.NewHandler(nil, options)
	require.Error(t, err)
}

func TestGraphQLUnsupportedTransport(t *testing.T) {
	t.Parallel()

	for _, mediaType := range []string{"application/xml", ""} {
		handler, calls := testHandler(t, testOptions(t), behaviorRead)
		request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/graphql",
			strings.NewReader(`{"query":"{publicLocales{code}}"}`))
		request.Header.Set("Content-Type", mediaType)

		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		assert.Equal(t, http.StatusUnsupportedMediaType, response.Code)
		assert.EqualValues(t, 0, calls.Load())
		assertClientError(t, response, "UNSUPPORTED_MEDIA_TYPE")
	}
}
