//go:build integration

package ory_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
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

const fixturePasswordMethod = "password"

const fixtureSessionCookieName = "ory_kratos_session"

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
	}{Method: fixturePasswordMethod, Identifier: account.email, Password: account.password}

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

func (fixture *oryFixture) browserRequest(
	t *testing.T, method, path string, body []byte, cookies []*http.Cookie,
) fixtureReply {
	t.Helper()

	ctx, cancel := context.WithTimeout(t.Context(), fixtureLoginTimeout)
	defer cancel()

	request, err := http.NewRequestWithContext(ctx, method, fixture.publicURL+path, bytes.NewReader(body))
	require.NoError(t, err)
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Accept", "application/json")
	request.Header.Set("Origin", "https://cms.example.test")

	for _, cookie := range cookies {
		request.AddCookie(cookie)
	}

	response, err := sendFixtureRequest(request)
	require.NoError(t, err)

	return response
}

func browserFlowValues(t *testing.T, body []byte) (string, string) {
	t.Helper()

	var flow struct {
		ID string `json:"id"`
		UI struct {
			Nodes []struct {
				Attributes struct {
					Name  string          `json:"name"`
					Value json.RawMessage `json:"value"`
				} `json:"attributes"`
			} `json:"nodes"`
		} `json:"ui"`
	}

	require.NoError(t, json.Unmarshal(body, &flow))

	_, err := identifier.Parse(flow.ID)
	require.NoError(t, err)

	for _, node := range flow.UI.Nodes {
		if node.Attributes.Name == "csrf_token" {
			var csrf string

			require.NoError(t, json.Unmarshal(node.Attributes.Value, &csrf))
			present := csrf != ""
			require.True(t, present, "browser flow must supply a CSRF token")

			return flow.ID, csrf
		}
	}

	t.Fatal("browser flow did not supply a CSRF node")

	return "", ""
}

func (fixture *oryFixture) loginBrowser(t *testing.T, account fixtureAccount) fixtureSession {
	t.Helper()

	flow := fixture.browserRequest(t, http.MethodGet, "/self-service/login/browser", nil, nil)
	require.Equal(t, http.StatusOK, flow.status)

	assertBrowserCookieScope(t, flow.cookies)

	flowID, csrf := browserFlowValues(t, flow.body)
	input := struct {
		Method     string `json:"method"`
		Identifier string `json:"identifier"`
		Password   string `json:"password"`
		CSRFToken  string `json:"csrf_token"`
	}{Method: fixturePasswordMethod, Identifier: account.email, Password: account.password, CSRFToken: csrf}

	encoded, err := json.Marshal(input)
	require.NoError(t, err)
	rejected := fixture.browserRequest(t, http.MethodPost,
		"/self-service/login?flow="+url.QueryEscape(flowID), encoded, nil)
	require.Equal(t, http.StatusForbidden, rejected.status, "browser login must require the matching CSRF cookie")

	response := fixture.browserRequest(t, http.MethodPost,
		"/self-service/login?flow="+url.QueryEscape(flowID), encoded, flow.cookies)
	require.Equal(t, http.StatusOK, response.status)

	csrfExposed := fixture.logs.contains(csrf)
	assert.False(t, csrfExposed, "provider logs must redact the browser CSRF token")

	for _, cookie := range flow.cookies {
		exposed := fixture.logs.contains(cookie.Value)
		assert.False(t, exposed, "provider logs must redact browser flow cookies")
	}

	var authenticated struct {
		Session struct {
			ID string `json:"id"`
		} `json:"session"`
	}

	require.NoError(t, json.Unmarshal(response.body, &authenticated))
	_, err = identifier.Parse(authenticated.Session.ID)
	require.NoError(t, err)

	for _, cookie := range response.cookies {
		if cookie.Name == fixtureSessionCookieName {
			assert.True(t, cookie.Secure)
			assert.True(t, cookie.HttpOnly)
			assert.Equal(t, http.SameSiteLaxMode, cookie.SameSite)
			assert.Equal(t, "/", cookie.Path)

			present := cookie.Value != ""
			require.True(t, present, "browser login must issue a real signed session cookie")

			return fixtureSession{id: authenticated.Session.ID, token: cookie.Value}
		}
	}

	t.Fatal("browser login did not issue a session cookie")

	return fixtureSession{id: "", token: ""}
}

func assertBrowserCookieScope(t *testing.T, cookies []*http.Cookie) {
	t.Helper()

	digest := sha256.Sum256([]byte("https://cms.example.test/auth/"))
	expected := "csrf_token_" + hex.EncodeToString(digest[:])
	found := false

	for _, cookie := range cookies {
		if cookie.Name == expected {
			found = true
		}
	}

	assert.True(t, found, "CSRF cookie name must match the configured public base URL hash")
}
