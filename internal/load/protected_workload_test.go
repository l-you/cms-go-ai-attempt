package load_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/identity"
	"github.com/RevoTale/cms-go/internal/load"
)

func TestProtectedWorkloadCountsRealMixedHTTP(t *testing.T) {
	t.Parallel()

	userID, err := identifier.Parse("017f22e2-79b0-7cc3-98c4-dc0c0c07398f")
	require.NoError(t, err)

	var private atomic.Int64

	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		body := completeLocaleResponse

		switch request.URL.Path {
		case "/health/live":
			body = `{"status":"live"}`
		case "/health/ready":
			body = `{"status":"ready"}`
		default:
			input, readErr := io.ReadAll(io.LimitReader(request.Body, 4096))
			assert.NoError(t, readErr)

			if strings.Contains(string(input), "viewer") {
				private.Add(1)

				body = `{"data":{"viewer":{"id":"017f22e2-79b0-7cc3-98c4-dc0c0c07398f","role":"EDITOR"}}}`
			}
		}

		_, writeErr := io.WriteString(writer, body)
		assert.NoError(t, writeErr)
	}))
	defer server.Close()

	result, err := load.RunProtectedWorkload(t.Context(), server.Client(), server.URL, 1,
		load.ExpectedViewer{ID: userID, Role: identity.Editor})
	require.NoError(t, err)
	assert.Equal(t, 100, result.Successful)
	assert.Equal(t, 100, result.CompletedInWindow)
	assert.Zero(t, result.Failures)
	assert.EqualValues(t, 25, private.Load())
	require.Positive(t, result.ElapsedNS)
	assert.InDelta(t, float64(result.CompletedInWindow)/result.ElapsedNS.Seconds(),
		result.AchievedPerSecond, 1e-9)
}

func TestProtectedWorkloadRejectsAbsentPrincipalBeforeHTTP(t *testing.T) {
	t.Parallel()

	var missing load.ExpectedViewer

	_, err := load.RunProtectedWorkload(t.Context(), http.DefaultClient, "http://127.0.0.1:1", 1,
		missing)
	require.Error(t, err)
}
