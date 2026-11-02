//go:build integration

package ory_test

import (
	"crypto/rand"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/ory/admin"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/identity"
)

func TestIdentityDirectoryNativePublicRedirectStaysUncertain(t *testing.T) {
	t.Parallel()

	fixture := startOryFixture(t)
	commandID, err := identifier.Parse("017f22e2-79b0-7cc3-98c4-dc0c0c07398f")
	require.NoError(t, err)
	email, err := identity.ParseEmail(strings.ToLower(rand.Text()) + "@example.test")
	require.NoError(t, err)
	miswired, err := admin.NewDirectory(fixture.publicURL, time.Second)
	require.NoError(t, err)
	t.Cleanup(miswired.CloseIdleConnections)
	_, createErr := miswired.Create(t.Context(), commandID, email)
	request, err := http.NewRequestWithContext(t.Context(), http.MethodPost,
		fixture.publicURL+"/admin/identities", strings.NewReader("{}"))
	require.NoError(t, err)
	request.Header.Set("Accept", "application/json")
	request.Header.Set("Content-Type", "application/json")
	response, err := sendFixtureRequest(request)
	require.NoError(t, err)
	require.Equal(t, http.StatusTemporaryRedirect, response.status)
	assertNativeIdentityFailure(t, createErr, application.IdentityUncertain)

	actual, err := admin.NewDirectory(fixture.adminURL, time.Second)
	require.NoError(t, err)
	t.Cleanup(actual.CloseIdleConnections)
	_, found, err := actual.Find(t.Context(), commandID, email)
	require.NoError(t, err)
	require.False(t, found, "the native public endpoint must not create an Admin identity")
}

func assertNativeIdentityFailure(t *testing.T, err error, kind application.IdentityFailureKind) {
	t.Helper()

	require.ErrorIs(t, err, application.ErrIdentityAdministrationUnavailable)

	var failure application.IdentityFailureError

	require.ErrorAs(t, err, &failure)
	evidence, valid := failure.Evidence()
	require.True(t, valid)
	require.Equal(t, kind, evidence.Kind)
}
