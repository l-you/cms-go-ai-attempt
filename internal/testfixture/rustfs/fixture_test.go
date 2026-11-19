//go:build s3integration

package rustfs_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/testfixture/rustfs"
)

func TestFixtureOwnsPrivateSignedStorage(t *testing.T) {
	t.Parallel()

	fixture := rustfs.Start(t.Context(), t)
	fixture.EnableVersioning(t.Context(), t)

	path := "/" + rustfs.Bucket + "/fixture.bin"

	for _, step := range []struct {
		method string
		status int
	}{
		{http.MethodPut, http.StatusOK},
		{http.MethodHead, http.StatusOK},
		{http.MethodGet, http.StatusOK},
	} {
		response := fixture.SignedEmptyRequest(t.Context(), t, step.method, path)
		require.NoError(t, response.Body.Close())
		require.Equal(t, step.status, response.StatusCode)
	}

	request, err := http.NewRequestWithContext(t.Context(), http.MethodGet, fixture.Endpoint+path, http.NoBody)
	require.NoError(t, err)
	response, err := fixture.Client.Do(request)

	require.NoError(t, err)
	require.NoError(t, response.Body.Close())
	require.Equal(t, http.StatusForbidden, response.StatusCode)
}

func TestFixtureSeparatesStoresAndSigningCredentials(t *testing.T) {
	t.Parallel()

	first := rustfs.Start(t.Context(), t)
	second := rustfs.Start(t.Context(), t)
	path := "/" + rustfs.Bucket + "/fixture.bin"
	response := first.SignedEmptyRequest(t.Context(), t, http.MethodPut, path)
	require.NoError(t, response.Body.Close())
	require.Equal(t, http.StatusOK, response.StatusCode)

	response = second.SignedEmptyRequest(t.Context(), t, http.MethodHead, path)
	require.NoError(t, response.Body.Close())
	require.Equal(t, http.StatusNotFound, response.StatusCode)

	second.Endpoint = first.Endpoint
	response = second.SignedEmptyRequest(t.Context(), t, http.MethodGet, path)

	require.NoError(t, response.Body.Close())
	require.Equal(t, http.StatusForbidden, response.StatusCode)
}
