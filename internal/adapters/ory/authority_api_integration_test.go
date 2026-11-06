//go:build integration

package ory_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/ory/session"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/identity"
	"github.com/RevoTale/cms-go/internal/core/jobs"
)

const authorityClientCommand = "880052ae-d32c-4b56-b82d-0dc711080913"

func TestAuthorityNativeAPIAndWorkerProcesses(t *testing.T) {
	t.Parallel()

	native := startOryFixture(t)
	owner := native.createPasswordIdentity(t)
	subject := native.createPasswordIdentity(t)
	ownerSession := native.loginNative(t, owner)
	subjectSession := native.loginNative(t, subject)
	fixture, workerURL := isolateProvisionCMS(t, native)
	ownerID := insertIsolatedMapping(t, fixture, owner, identity.Owner)
	subjectID := insertIsolatedMapping(t, fixture, subject, identity.Editor)

	endpoint, logs := startProvisionAPIProcess(t, fixture)
	assertNativeAPIViewer(t, endpoint, subjectSession.token, subjectID, "EDITOR")

	denied := nativeRoleReply(t, endpoint, ownerSession.token, ownerID, "EDITOR")
	require.Contains(t, string(denied.body), `"code":"LAST_ACTIVE_OWNER"`)
	promoted := nativeRoleReply(t, endpoint, ownerSession.token, subjectID, "OWNER")
	require.Contains(t, string(promoted.body), `"__typename":"UserRoleChanged"`)
	assertNativeAPIViewer(t, endpoint, subjectSession.token, subjectID, "OWNER")

	jobID := disableNativeUser(t, endpoint, ownerSession.token, subjectID)
	assert.JSONEq(t, `{"data":{"viewer":null,"again":null}}`,
		string(apiViewerReply(t, endpoint, subjectSession.token).body))
	verifyNativeDeactivation(t, fixture, workerURL, jobID, subjectSession.token)

	for _, value := range []string{ownerSession.token, subjectSession.token, owner.email, subject.email} {
		assert.False(t, logs.contains(value))
	}
}

func nativeRoleReply(t *testing.T, endpoint, token, target, role string) fixtureReply {
	t.Helper()

	query := fmt.Sprintf(`mutation { changeUserRole(input: {commandId: %q, userId: %q, role: %s}) {
		__typename ... on UserRoleChanged { userId } ... on AuthorityDenied { code }
	} }`, authorityClientCommand, target, role)

	return nativeAuthorityReply(t, endpoint, token, query)
}

func disableNativeUser(t *testing.T, endpoint, token, target string) string {
	t.Helper()

	query := fmt.Sprintf(`mutation { disableUser(input: {commandId: %q, userId: %q}) {
		__typename ... on UserDisabled { userId jobId } ... on AuthorityDenied { code }
	} }`, authorityClientCommand, target)
	first := nativeAuthorityReply(t, endpoint, token, query)
	second := nativeAuthorityReply(t, endpoint, token, query)
	assert.JSONEq(t, string(first.body), string(second.body))

	var accepted struct {
		Data struct {
			DisableUser struct {
				UserID string `json:"userId"`
				JobID  string `json:"jobId"`
			} `json:"disableUser"`
		} `json:"data"`
	}

	require.NoError(t, json.Unmarshal(first.body, &accepted))
	require.Equal(t, target, accepted.Data.DisableUser.UserID)
	jobID, err := identifier.Parse(accepted.Data.DisableUser.JobID)
	require.NoError(t, err)
	require.True(t, jobID.IsV7())

	return jobID.String()
}

func nativeAuthorityReply(t *testing.T, endpoint, token, query string) fixtureReply {
	t.Helper()

	body, err := json.Marshal(struct {
		Query string `json:"query"`
	}{Query: query})
	require.NoError(t, err)

	reply := apiGraphQLReply(t, endpoint, token, string(body))
	require.Equal(t, http.StatusOK, reply.status)

	return reply
}

func verifyNativeDeactivation(t *testing.T, fixture *oryFixture, workerURL, jobID, token string) {
	t.Helper()

	verifier, err := session.NewVerifier(fixture.publicURL, time.Second)
	require.NoError(t, err)
	t.Cleanup(verifier.CloseIdleConnections)

	credential, err := application.NewBearerCredential(token)
	require.NoError(t, err)
	_, err = verifier.Verify(t.Context(), credential)
	require.NoError(t, err, "Ory session must still be valid before the worker runs")

	process := startWorkerProcess(t, workerURL, fixture.adminURL)
	waitWorkerReady(t, process)
	waitPollState(t, fixture, jobID, jobs.Succeeded)

	_, err = verifier.Verify(t.Context(), credential)
	require.ErrorIs(t, err, application.ErrUnauthenticated)
	require.NoError(t, process.stop(t))
}
