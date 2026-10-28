//go:build integration

package postgres_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/transport/graphql"
)

func TestGraphQLLimitsBeforeRealSQL(t *testing.T) {
	t.Parallel()

	trace := cancellationTrace{started: make(chan struct{}), finished: make(chan error, 1)}
	service := application.NewLocales(postgres.NewLocaleReader(localeConnection(t, trace)))
	options := localeGraphQLOptions(t)
	options.Limits.Depth = 1
	endpoint, err := graphql.NewHandler(service, options)
	require.NoError(t, err)

	body := `{"query":"{ publicLocales { code } }"}`
	request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/graphql", strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")

	response := httptest.NewRecorder()
	endpoint.ServeHTTP(response, request)
	assert.Equal(t, http.StatusBadRequest, response.Code)
	assert.Contains(t, response.Body.String(), `"code":"QUERY_LIMIT"`)

	select {
	case <-trace.started:
		t.Fatal("rejected GraphQL request reached the actual pgx connection")
	default:
	}
}
