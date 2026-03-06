package http_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/RevoTale/go-cms-rewrite/internal/bootstrap"
	apphttp "github.com/RevoTale/go-cms-rewrite/internal/http"
	"github.com/stretchr/testify/require"
)

func TestRouter_GraphQLHealth(t *testing.T) {
	t.Helper()

	registry, err := bootstrap.BuildRegistry()
	require.NoError(t, err)

	router := apphttp.NewRouter(registry)
	request := httptest.NewRequest(http.MethodPost, "/api/graphql", strings.NewReader(`{"query":"{ health }"}`))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)
	require.Equal(t, http.StatusOK, response.Code)
	require.Contains(t, response.Body.String(), `"health":"ok"`)
}

func TestRouter_Healthz(t *testing.T) {
	t.Helper()

	registry, err := bootstrap.BuildRegistry()
	require.NoError(t, err)

	router := apphttp.NewRouter(registry)
	request := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)
	require.Equal(t, http.StatusOK, response.Code)
	require.Equal(t, "ok", strings.TrimSpace(response.Body.String()))
}
