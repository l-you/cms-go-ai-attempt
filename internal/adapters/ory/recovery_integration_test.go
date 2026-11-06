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

	"github.com/jackc/pgx/v5"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/identity"
	"github.com/RevoTale/cms-go/internal/core/jobs"
)

func TestProvisionedIdentityNativeRecovery(t *testing.T) {
	t.Parallel()

	fixture, endpoint, account, localID := provisionRecoveryIdentity(t, "FEATURE_FLAGS_USE_CONTINUE_WITH_TRANSITIONS=true")
	connection := legacyCredentialDatabase(t, fixture)
	assertStoredPasswordCount(t, connection, account.id, 0)
	require.Equal(t, http.StatusBadRequest, fixture.passwordLoginReply(t, account).status)

	invitation := createNativeRecovery(t, fixture, account.id)

	wrong := "0" + invitation.code[1:]
	if wrong == invitation.code {
		wrong = "1" + invitation.code[1:]
	}

	invalid := submitRecovery(t, fixture, invitation.flow, wrong)
	assertNoRecoverySession(t, invalid)
	assertRecoverySessionCount(t, connection, account.id, 0)

	accepted := submitRecovery(t, fixture, invitation.flow, invitation.code)
	require.Equal(t, http.StatusOK, accepted.status)
	continuation := decodeRecoveryContinuation(t, accepted)
	require.NotEmpty(t, continuation.token, "successful recovery must issue a native session")
	_, err := identifier.Parse(continuation.settings)
	require.NoError(t, err)

	replay := submitRecovery(t, fixture, invitation.flow, invitation.code)
	assertNoRecoverySession(t, replay)
	assertRecoverySessionCount(t, connection, account.id, 1)
	setRecoveredPassword(t, fixture, continuation, account.password)
	assertStoredPasswordCount(t, connection, account.id, 1)

	authenticated := fixture.loginNative(t, account)
	assertNativeAPIViewer(t, endpoint, authenticated.token, localID, "EDITOR")
	fixture.assertSessionLogsRedacted(t, account, authenticated)

	for _, value := range []string{invitation.code, continuation.token} {
		assert.False(t, fixture.logs.contains(value), "recovery secrets must stay out of provider logs")
	}
}

func provisionRecoveryIdentity(t *testing.T, settings ...string) (*oryFixture, string, fixtureAccount, string) {
	t.Helper()

	native := startOryFixtureWithSchema(t, "", settings...)
	owner := native.createPasswordIdentity(t)
	authenticated := native.loginNative(t, owner)
	fixture, workerURL := isolateProvisionCMS(t, native)
	actor := insertIsolatedMapping(t, fixture, owner, identity.Owner)
	endpoint, _ := startProvisionAPIProcess(t, fixture)
	email := strings.ToLower(rand.Text()) + "@example.test"
	work := acceptNativeProvision(t, fixture, endpoint, authenticated.token, actor, email)
	process := startWorkerProcess(t, workerURL, fixture.adminURL)
	waitWorkerReady(t, process)
	waitPollState(t, fixture, work.id, jobs.Succeeded)
	require.NoError(t, process.stop(t))

	var external, localID string

	err := fixture.database.admin.QueryRow(t.Context(),
		"SELECT ory_identity_id::text, id::text FROM cms_users WHERE email = $1", email).Scan(&external, &localID)
	require.NoError(t, err)

	return fixture, endpoint, fixtureAccount{id: external, email: email, password: rand.Text() + rand.Text()}, localID
}

type nativeRecovery struct {
	code string
	flow string
}

func createNativeRecovery(t *testing.T, fixture *oryFixture, identityID string) nativeRecovery {
	t.Helper()

	encoded, err := json.Marshal(struct {
		IdentityID string `json:"identity_id"`
		FlowType   string `json:"flow_type"`
	}{IdentityID: identityID, FlowType: "api"})
	require.NoError(t, err)
	reply := fixture.postJSON(t, fixture.adminURL+"/admin/recovery/code", encoded)
	require.Equal(t, http.StatusCreated, reply.status)

	var result struct {
		Code string `json:"recovery_code"`
		Link string `json:"recovery_link"`
	}

	require.NoError(t, json.Unmarshal(reply.body, &result))
	require.NotEmpty(t, result.Code, "private Kratos recovery code must exist")
	link, err := url.Parse(result.Link)
	parsed := err == nil
	require.True(t, parsed, "provider recovery link must parse")

	flow := link.Query().Get("flow")
	_, err = identifier.Parse(flow)
	require.NoError(t, err)

	return nativeRecovery{code: result.Code, flow: flow}
}

func submitRecovery(t *testing.T, fixture *oryFixture, flow, code string) fixtureReply {
	t.Helper()

	encoded, err := json.Marshal(struct {
		Method string `json:"method"`
		Code   string `json:"code"`
	}{Method: fixtureRecoveryMethod, Code: code})
	require.NoError(t, err)

	return fixture.postJSON(t, fixture.publicURL+"/self-service/recovery?flow="+url.QueryEscape(flow), encoded)
}

type recoveryContinuation struct {
	token         string
	settings      string
	topLevelToken bool
}

func decodeRecoveryContinuation(t *testing.T, reply fixtureReply) recoveryContinuation {
	t.Helper()

	var response struct {
		SessionToken    string `json:"session_token"`
		OrySessionToken string `json:"ory_session_token"`
		ContinueWith    []struct {
			Action string `json:"action"`
			Token  string `json:"ory_session_token"`
			Flow   struct {
				ID string `json:"id"`
			} `json:"flow"`
		} `json:"continue_with"`
	}

	require.NoError(t, json.Unmarshal(reply.body, &response))

	continuation := recoveryContinuation{token: "", settings: "",
		topLevelToken: response.SessionToken != "" || response.OrySessionToken != "",
	}

	for _, item := range response.ContinueWith {
		switch item.Action {
		case "set_ory_session_token":
			continuation.token = item.Token
		case "show_settings_ui":
			continuation.settings = item.Flow.ID
		}
	}

	return continuation
}

func assertNoRecoverySession(t *testing.T, reply fixtureReply) {
	t.Helper()

	continuation := decodeRecoveryContinuation(t, reply)
	assert.True(t, continuation.token == "" && continuation.settings == "", "no recovery continuation may be issued")
	assert.False(t, continuation.topLevelToken, "no top-level recovery token may be issued")

	for _, cookie := range reply.cookies {
		assert.NotEqual(t, fixtureSessionCookieName, cookie.Name)
	}
}

func setRecoveredPassword(t *testing.T, fixture *oryFixture, continuation recoveryContinuation, password string) {
	t.Helper()

	encoded, err := json.Marshal(struct {
		Method   string `json:"method"`
		Password string `json:"password"`
	}{Method: fixturePasswordMethod, Password: password})
	require.NoError(t, err)

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	address := fixture.publicURL + "/self-service/settings?flow=" + url.QueryEscape(continuation.settings)
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, address, bytes.NewReader(encoded))
	require.NoError(t, err)
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Accept", "application/json")
	request.Header.Set("X-Session-Token", continuation.token)
	reply, err := sendFixtureRequest(request)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, reply.status)
}

func assertRecoverySessionCount(t *testing.T, connection *pgx.Conn, externalID string, expected int) {
	t.Helper()

	var count int

	err := connection.QueryRow(t.Context(),
		"SELECT count(*) FROM sessions WHERE identity_id = $1", externalID).Scan(&count)
	require.NoError(t, err)
	assert.Equal(t, expected, count)
}

func assertStoredPasswordCount(t *testing.T, connection *pgx.Conn, externalID string, expected int) {
	t.Helper()

	var count int

	err := connection.QueryRow(t.Context(),
		"SELECT count(*) FROM identity_credentials WHERE identity_id = $1 "+
			"AND coalesce(config->>'hashed_password', '') <> ''", externalID).Scan(&count)
	require.NoError(t, err)
	require.Equal(t, expected, count, "count of stored password hashes")
}
