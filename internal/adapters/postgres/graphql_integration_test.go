//go:build integration

package postgres_test

import (
	"encoding/json"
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

func TestPublicLocalesGraphQL(t *testing.T) {
	t.Parallel()

	service := application.NewLocales(postgres.NewLocaleReader(localeConnection(t)))
	handler := graphql.NewHandler(service)
	body := `{"query":"{ publicLocales { code displayName isDefault } }"}`
	request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/graphql", strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")

	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	require.Equal(t, http.StatusOK, response.Code)

	var decoded struct {
		Data struct {
			PublicLocales []struct {
				Code        string `json:"code"`
				DisplayName string `json:"displayName"`
				IsDefault   bool   `json:"isDefault"`
			} `json:"publicLocales"`
		} `json:"data"`
		Errors []json.RawMessage `json:"errors"`
	}

	require.NoError(t, json.Unmarshal(response.Body.Bytes(), &decoded))
	assert.Empty(t, decoded.Errors)
	require.Len(t, decoded.Data.PublicLocales, 8)
	assert.Equal(t, "EN_US", decoded.Data.PublicLocales[0].Code)
	assert.Equal(t, "English", decoded.Data.PublicLocales[0].DisplayName)
	assert.True(t, decoded.Data.PublicLocales[0].IsDefault)
	assert.Equal(t, "UK_UA", decoded.Data.PublicLocales[1].Code)
}
