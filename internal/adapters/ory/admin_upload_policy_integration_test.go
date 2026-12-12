//go:build integration

package ory_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

func assertStaticAdminUploadPolicy(t *testing.T, endpoint, origin string) {
	t.Helper()

	ctx, cancel := context.WithTimeout(t.Context(), fixtureHTTPTimeout)
	defer cancel()

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint+"/admin/", nil)
	require.NoError(t, err)

	var client http.Client

	client.CheckRedirect = func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse }
	defer client.CloseIdleConnections()

	response, err := client.Do(request)
	require.NoError(t, err)

	defer func() { _ = response.Body.Close() }()

	require.Equal(t, http.StatusOK, response.StatusCode)
	require.Contains(t, response.Header.Get("Content-Security-Policy"),
		"img-src 'self' https://images.example.test:9443;")
	require.Contains(t, response.Header.Get("Content-Security-Policy"), "; connect-src 'self' "+origin+";")
}
