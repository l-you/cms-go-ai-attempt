//go:build integration

package ory_test

import (
	"crypto/rand"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSessionNativeLoginProtocol(t *testing.T) {
	t.Parallel()

	fixture := startOryFixture(t)
	account := fixture.createPasswordIdentity(t)
	session := fixture.loginNative(t, account)
	response := fixture.authorizedWhoami(t, session.token)
	assert.Equal(t, http.StatusOK, response.status)

	var actual struct {
		ID        string    `json:"id"`
		Active    bool      `json:"active"`
		ExpiresAt time.Time `json:"expires_at"`
		Identity  struct {
			ID       string `json:"id"`
			State    string `json:"state"`
			SchemaID string `json:"schema_id"`
			Traits   struct {
				Email string `json:"email"`
			} `json:"traits"`
		} `json:"identity"`
	}

	require.NoError(t, json.Unmarshal(response.body, &actual))
	sameSession := session.id == actual.ID
	assert.True(t, sameSession, "whoami must return the issued session")
	assert.True(t, actual.Active)
	assert.True(t, actual.ExpiresAt.After(time.Now()))
	assert.Equal(t, account.id, actual.Identity.ID)
	assert.Equal(t, "active", actual.Identity.State)
	assert.Equal(t, "cms", actual.Identity.SchemaID)
	sameEmail := account.email == actual.Identity.Traits.Email
	assert.True(t, sameEmail, "whoami must identify the provisioned mailbox")

	invalid := fixture.authorizedWhoami(t, "opaque-invalid-session")
	assert.Equal(t, http.StatusUnauthorized, invalid.status)

	incorrect := account
	incorrect.password = rand.Text() + rand.Text()
	rejected := fixture.passwordLoginReply(t, incorrect)
	assert.Equal(t, http.StatusBadRequest, rejected.status)

	fixture.revokeSession(t, session)
	revoked := fixture.authorizedWhoami(t, session.token)
	assert.Equal(t, http.StatusUnauthorized, revoked.status)
	fixture.assertSessionLogsRedacted(t, account, session)
	fixture.assertSessionLogsRedacted(t, incorrect, session)
}
