//go:build integration

package postgres_test

import (
	"crypto/rand"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func assertMountedAPIAuthentication(t *testing.T, address string) string {
	t.Helper()

	const query = `{"query":"{viewer{id role} publicLocales{code}}"}`

	endpoint := "http://" + address
	status, body, err := apiRequest(t.Context(), endpoint+"/graphql", query)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, status)
	assert.Contains(t, body, `"viewer":null`)
	assert.NotContains(t, body, `"errors"`)
	assert.Contains(t, body, `"code":"EN_US"`)

	token := rand.Text()
	status, body, err = apiCredentialRequest(t.Context(), endpoint+"/graphql", query, token)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, status)
	assert.Contains(t, body, `"code":"AUTH_UNAVAILABLE"`)
	assert.Contains(t, body, `"code":"EN_US"`)
	assert.NotContains(t, body, token)

	status, _, err = apiRequest(t.Context(), endpoint+"/auth/sessions/whoami", "")
	require.NoError(t, err)
	assert.Equal(t, http.StatusBadGateway, status)

	for _, path := range []string{
		"/auth/../auth/sessions/whoami", "/auth//sessions/whoami", "/%61uth/sessions/whoami",
		"/auth/%25sessions/whoami", "/auth/admin/identities",
	} {
		status, _, err = apiRequest(t.Context(), endpoint+path, "")
		require.NoError(t, err)
		assert.Equal(t, http.StatusNotFound, status)
	}

	status, _, err = apiRequest(t.Context(), endpoint+"/health/ready", "")
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, status)

	return token
}
