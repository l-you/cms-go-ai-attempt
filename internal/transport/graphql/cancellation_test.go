package graphql_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestGraphQLCanceledBeforeDispatchReturnsProtocolError(t *testing.T) {
	t.Parallel()

	for _, deadline := range []bool{true, false} {
		code := "REQUEST_CANCELED"
		if deadline {
			code = "REQUEST_TIMEOUT"
		}

		t.Run(code, func(t *testing.T) {
			t.Parallel()

			var (
				ctx    context.Context
				cancel context.CancelFunc
			)

			if deadline {
				ctx, cancel = context.WithDeadline(t.Context(), time.Now().Add(-time.Second))
			} else {
				ctx, cancel = context.WithCancel(t.Context())
				cancel()
			}

			defer cancel()

			handler, calls := testHandler(t, testOptions(t), behaviorRead)
			request := httptest.NewRequestWithContext(ctx, http.MethodPost, "/graphql",
				strings.NewReader(`{"query":"{publicLocales{code}}"}`))
			request.Header.Set("Content-Type", "application/json")

			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)
			assert.EqualValues(t, 0, calls.Load())
			assertClientError(t, response, code)
		})
	}
}
