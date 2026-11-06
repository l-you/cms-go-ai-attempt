//go:build integration

package ory_test

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/identity"
	"github.com/RevoTale/cms-go/internal/core/jobs"
)

func TestProvisionNativeAPIAndWorkerProcesses(t *testing.T) {
	t.Parallel()

	native := startOryFixture(t)
	account := native.createPasswordIdentity(t)
	authenticated := native.loginNative(t, account)
	fixture, workerURL := isolateProvisionCMS(t, native)

	var actor string

	err := fixture.database.admin.QueryRow(t.Context(),
		"INSERT INTO cms_users (id, ory_identity_id, email, user_role, active) "+
			"VALUES (uuidv7(), $1, $2, 1, true) RETURNING id::text", account.id, account.email).Scan(&actor)
	require.NoError(t, err)

	endpoint, logs := startProvisionAPIProcess(t, fixture)
	email := strings.ToLower(rand.Text()) + "@example.test"
	work := acceptNativeProvision(t, fixture, endpoint, authenticated.token, actor, email)
	process := startWorkerProcess(t, workerURL, fixture.adminURL)
	waitWorkerReady(t, process)
	waitPollState(t, fixture, work.id, jobs.Succeeded)
	assertPollProvisioned(t, fixture, work, 1)
	require.NoError(t, process.stop(t))

	assert.False(t, logs.contains(email))
	assert.False(t, logs.contains(authenticated.token))
	assert.False(t, logs.contains(fixture.database.apiURL))
	assert.False(t, process.logs.contains(email))
}

func acceptNativeProvision(
	t *testing.T, fixture *oryFixture, endpoint, token, actor, email string,
) queuedPollIdentity {
	t.Helper()

	const clientCommand = "880052ae-d32c-4b56-b82d-0dc711080911"

	first := nativeProvisionReply(t, endpoint, token, clientCommand, email)
	replayed := nativeProvisionReply(t, endpoint, token, clientCommand, strings.ToUpper(email))
	assert.JSONEq(t, string(first.body), string(replayed.body))
	conflict := nativeProvisionReply(t, endpoint, token, clientCommand, "changed-"+email)
	assert.JSONEq(t, `{"data":{"provisionIdentity":{"__typename":"CommandConflict","code":"COMMAND_CONFLICT"}}}`,
		string(conflict.body))

	throttled := nativeProvisionReply(t, endpoint, token, "880052ae-d32c-4b56-b82d-0dc711080912", "other-"+email)
	assert.Contains(t, string(throttled.body), `"code":"RATE_LIMITED"`)

	var accepted struct {
		Data struct {
			ProvisionIdentity struct {
				JobID string `json:"jobId"`
			} `json:"provisionIdentity"`
		} `json:"data"`
	}

	require.NoError(t, json.Unmarshal(first.body, &accepted))
	jobID, err := identifier.Parse(accepted.Data.ProvisionIdentity.JobID)
	require.NoError(t, err)
	require.True(t, jobID.IsV7())

	var queued bool

	err = fixture.database.admin.QueryRow(t.Context(),
		"SELECT j.job_state = 1 AND j.created_by = $2 AND k.result_job_id = j.id "+
			"AND k.command_id = $3 AND (SELECT count(*) FROM jobs) = 1 "+
			"AND (SELECT count(*) FROM audit_events) = 1 "+
			"FROM jobs j JOIN idempotency_keys k ON k.result_job_id = j.id WHERE j.id = $1",
		jobID.String(), actor, clientCommand).Scan(&queued)
	require.NoError(t, err)
	require.True(t, queued)

	mailbox, err := identity.ParseEmail(email)
	require.NoError(t, err)

	return queuedPollIdentity{
		id:    jobID.String(),
		input: jobs.ProvisionIdentityInput{CommandID: jobID, Email: mailbox, Role: identity.Editor},
	}
}

func nativeProvisionReply(t *testing.T, endpoint, token, command, email string) fixtureReply {
	t.Helper()

	query := fmt.Sprintf(`mutation { provisionIdentity(input: {commandId: %q, email: %q, role: EDITOR}) {
		__typename ... on ProvisionAccepted { jobId } ... on CommandConflict { code }
	} }`, command, email)
	body, err := json.Marshal(struct {
		Query string `json:"query"`
	}{Query: query})
	require.NoError(t, err)

	reply := apiGraphQLReply(t, endpoint, token, string(body))
	require.Equal(t, http.StatusOK, reply.status)
	assert.NotContains(t, string(reply.body), email)

	return reply
}
