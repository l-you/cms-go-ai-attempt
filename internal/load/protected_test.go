package load_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/identity"
	"github.com/RevoTale/cms-go/internal/load"
)

func TestProtectedProbeValidatesExpectedPrincipal(t *testing.T) {
	t.Parallel()

	var missing load.ExpectedViewer

	userID, err := identifier.Parse("017f22e2-79b0-7cc3-98c4-dc0c0c07398f")
	require.NoError(t, err)

	expected := load.ExpectedViewer{ID: userID, Role: identity.Editor}
	request := load.ProtectedRequest(3)
	assert.Contains(t, request.Body, "viewer")
	require.NoError(t, load.ValidateProtectedResponse(request, http.StatusOK,
		[]byte(`{"data":{"viewer":{"id":"017f22e2-79b0-7cc3-98c4-dc0c0c07398f","role":"EDITOR"}}}`), expected))

	for _, body := range []string{
		`{"data":{"viewer":null}}`,
		`{"data":{"viewer":{"id":"017f22e2-79b0-7cc3-98c4-dc0c0c07398f","role":"OWNER"}}}`,
		`{"data":{"viewer":{"id":"017f22e2-79b0-7cc3-98c4-dc0c0c073980","role":"EDITOR"}}}`,
		`{"data":{"viewer":{"id":"017f22e2-79b0-7cc3-98c4-dc0c0c07398f","role":"EDITOR"}},"errors":[{}]}`,
		`{`,
	} {
		require.Error(t, load.ValidateProtectedResponse(request, http.StatusOK, []byte(body), expected))
	}

	require.Error(t, load.ValidateProtectedResponse(request, http.StatusUnauthorized, []byte("{}"), expected))
	require.Error(t, load.ValidateProtectedResponse(request, http.StatusOK, []byte("{}"), missing))
	require.NoError(t, load.ValidateProtectedResponse(load.ProtectedRequest(0), http.StatusOK,
		[]byte(`{"status":"live"}`), expected))
	require.NoError(t, load.ValidateProtectedResponse(load.ProtectedRequest(2), http.StatusOK,
		[]byte(completeLocaleResponse), expected))

	expected.Role = identity.Owner
	require.NoError(t, load.ValidateProtectedResponse(request, http.StatusOK,
		[]byte(`{"data":{"viewer":{"id":"017f22e2-79b0-7cc3-98c4-dc0c0c07398f","role":"OWNER"}}}`), expected))

	_, err = load.RunProtectedWorkload(t.Context(), nil, "http://127.0.0.1:1", 1, expected)
	require.Error(t, err)
}
