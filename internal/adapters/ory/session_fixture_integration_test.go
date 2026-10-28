//go:build integration

package ory_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/identifier"
)

const fixtureLoginTimeout = 5 * time.Second

type fixtureAccount struct {
	id       string
	email    string
	password string
}

type fixtureSession struct {
	id    string
	token string
}

func (fixture *oryFixture) createPasswordIdentity(t *testing.T) fixtureAccount {
	t.Helper()

	account := fixtureAccount{
		id: "", email: strings.ToLower(rand.Text()) + "@example.test", password: rand.Text() + rand.Text(),
	}

	var input struct {
		SchemaID string `json:"schema_id"`
		State    string `json:"state"`
		Traits   struct {
			Email string `json:"email"`
		} `json:"traits"`
		Credentials struct {
			Password struct {
				Config struct {
					Password string `json:"password"`
				} `json:"config"`
			} `json:"password"`
		} `json:"credentials"`
	}

	input.SchemaID, input.State, input.Traits.Email = "cms", "active", account.email
	input.Credentials.Password.Config.Password = account.password
	encoded, err := json.Marshal(input)
	require.NoError(t, err)
	response := fixture.postJSON(t, fixture.adminURL+"/admin/identities", encoded)
	require.Equal(t, http.StatusCreated, response.status)

	var identity struct {
		ID string `json:"id"`
	}

	require.NoError(t, json.Unmarshal(response.body, &identity))
	_, err = identifier.Parse(identity.ID)
	require.NoError(t, err)

	account.id = identity.ID

	return account
}

func (fixture *oryFixture) passwordLoginReply(t *testing.T, account fixtureAccount) fixtureReply {
	t.Helper()

	response := fixture.response(t, fixture.publicURL+"/self-service/login/api")
	require.Equal(t, http.StatusOK, response.status)

	var flow struct {
		ID string `json:"id"`
	}

	require.NoError(t, json.Unmarshal(response.body, &flow))
	_, err := identifier.Parse(flow.ID)
	require.NoError(t, err)

	input := struct {
		Method     string `json:"method"`
		Identifier string `json:"identifier"`
		Password   string `json:"password"`
	}{Method: "password", Identifier: account.email, Password: account.password}

	encoded, err := json.Marshal(input)
	require.NoError(t, err)
	response = fixture.postJSON(t, fixture.publicURL+"/self-service/login?flow="+url.QueryEscape(flow.ID), encoded)

	return response
}

func (fixture *oryFixture) loginNative(t *testing.T, account fixtureAccount) fixtureSession {
	t.Helper()

	response := fixture.passwordLoginReply(t, account)
	require.Equal(t, http.StatusOK, response.status)

	var authenticated struct {
		Token   string `json:"session_token"`
		Session struct {
			ID string `json:"id"`
		} `json:"session"`
	}

	require.NoError(t, json.Unmarshal(response.body, &authenticated))
	tokenPresent := authenticated.Token != ""
	require.True(t, tokenPresent, "native login must issue an actual session token")

	_, err := identifier.Parse(authenticated.Session.ID)
	require.NoError(t, err)

	return fixtureSession{id: authenticated.Session.ID, token: authenticated.Token}
}

func (fixture *oryFixture) postJSON(t *testing.T, address string, body []byte) fixtureReply {
	t.Helper()

	ctx, cancel := context.WithTimeout(t.Context(), fixtureLoginTimeout)
	defer cancel()

	request, err := http.NewRequestWithContext(ctx, http.MethodPost, address, bytes.NewReader(body))
	require.NoError(t, err)

	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Accept", "application/json")

	response, err := sendFixtureRequest(request)
	require.NoError(t, err)

	return response
}

func (fixture *oryFixture) authorizedWhoami(t *testing.T, token string) fixtureReply {
	t.Helper()

	ctx, cancel := context.WithTimeout(t.Context(), fixtureHTTPTimeout)
	defer cancel()

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, fixture.publicURL+"/sessions/whoami", nil)
	require.NoError(t, err)

	request.Header.Set("Authorization", "Bearer "+token)

	response, err := sendFixtureRequest(request)
	require.NoError(t, err)

	return response
}

func (fixture *oryFixture) assertSessionLogsRedacted(t *testing.T, account fixtureAccount, session fixtureSession) {
	t.Helper()

	assert.Less(t, fixture.logs.size(), fixtureLogLimit, "capture must be complete for a redaction assertion")

	for _, private := range []struct {
		name  string
		value string
	}{
		{name: "password", value: account.password},
		{name: "email", value: account.email},
		{name: "session identifier", value: session.id},
		{name: "session token", value: session.token},
	} {
		exposed := fixture.logs.contains(private.value)
		assert.False(t, exposed, "provider logs must redact %s", private.name)
	}
}

func (fixtureAccount) String() string { return "[fixture identity]" }

func (fixtureAccount) GoString() string { return "[fixture identity]" }

func (fixtureSession) String() string { return "[fixture session]" }

func (fixtureSession) GoString() string { return "[fixture session]" }

func (fixture *oryFixture) revokeSession(t *testing.T, session fixtureSession) {
	t.Helper()

	ctx, cancel := context.WithTimeout(t.Context(), fixtureHTTPTimeout)
	defer cancel()

	request, err := http.NewRequestWithContext(ctx, http.MethodDelete,
		fixture.adminURL+"/admin/sessions/"+session.id, nil)
	require.NoError(t, err)

	response, err := sendFixtureRequest(request)
	require.NoError(t, err)
	require.Equal(t, http.StatusNoContent, response.status)
}
