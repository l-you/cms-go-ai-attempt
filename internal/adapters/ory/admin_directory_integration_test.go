//go:build integration

package ory_test

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/ory/admin"
	"github.com/RevoTale/cms-go/internal/adapters/ory/session"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/identity"
)

func TestIdentityDirectoryCreatesAndResolvesStableCommand(t *testing.T) {
	t.Parallel()

	fixture := startOryFixture(t)
	directory, err := admin.NewDirectory(fixture.adminURL, time.Second)
	require.NoError(t, err)
	t.Cleanup(directory.CloseIdleConnections)

	commandID, err := identifier.Parse("017f22e2-79b0-7cc3-98c4-dc0c0c07398f")
	require.NoError(t, err)
	email, err := identity.ParseEmail(strings.ToLower(rand.Text()) + "@example.test")
	require.NoError(t, err)
	_, found, err := directory.Find(t.Context(), commandID, email)
	require.NoError(t, err)
	assert.False(t, found)
	created, err := directory.Create(t.Context(), commandID, email)
	require.NoError(t, err)
	require.True(t, created.Valid())
	resolved, found, err := directory.Find(t.Context(), commandID, email)
	require.NoError(t, err)
	require.True(t, found)
	assert.Equal(t, created, resolved)
	_, err = directory.Create(t.Context(), commandID, email)
	require.ErrorIs(t, err, application.ErrIdentityCommandConflict)
	assertNativeIdentityFailure(t, err, application.IdentityRejected)
	assert.NotContains(t, fmt.Sprintf("%v / %#v", err, err), email.String())

	listed := fixture.response(t, fixture.adminURL+"/admin/identities")
	require.Equal(t, http.StatusOK, listed.status)

	var identities []struct {
		ID string `json:"id"`
	}

	require.NoError(t, json.Unmarshal(listed.body, &identities))
	assert.Len(t, identities, 1, "stable external ID must prevent duplicate identities")

	exposed := fixture.logs.contains(email.String())
	assert.False(t, exposed, "provider logs must redact identity traits")
}

func TestIdentityDirectoryDeactivatesNativeSession(t *testing.T) {
	t.Parallel()

	fixture := startOryFixture(t)
	account := fixture.createPasswordIdentity(t)
	authenticated := fixture.loginNative(t, account)
	directory, err := admin.NewDirectory(fixture.adminURL, time.Second)
	require.NoError(t, err)
	t.Cleanup(directory.CloseIdleConnections)

	identityID, err := identifier.Parse(account.id)
	require.NoError(t, err)
	changed, err := directory.Deactivate(t.Context(), identityID)
	require.NoError(t, err)
	assert.True(t, changed)
	changed, err = directory.Deactivate(t.Context(), identityID)
	require.NoError(t, err)
	assert.True(t, changed, "repeating desired inactive state must remain safe")

	verifier, err := session.NewVerifier(fixture.publicURL, time.Second)
	require.NoError(t, err)
	t.Cleanup(verifier.CloseIdleConnections)

	credential, err := application.NewBearerCredential(authenticated.token)
	require.NoError(t, err)
	_, err = verifier.Verify(t.Context(), credential)
	require.ErrorIs(t, err, application.ErrUnauthenticated)
	fixture.assertSessionLogsRedacted(t, account, authenticated)
}
