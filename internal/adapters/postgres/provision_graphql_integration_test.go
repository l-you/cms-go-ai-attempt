//go:build integration

package postgres_test

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/transport/graphql"
)

type provisionGraphQLResult struct {
	Type  string `json:"typename"`
	JobID string `json:"jobId"`
	Code  string `json:"code"`
	Field string `json:"field"`
}

func TestRestrictedProvisionGraphQLCommitAndReplay(t *testing.T) {
	t.Parallel()

	role := newAPIRoleFixture(t)

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	pool, err := postgres.Open(ctx, role.address, 2)
	require.NoError(t, err)
	t.Cleanup(pool.Close)

	fixture := restrictedProvisionFixture(ctx, t, role, pool)
	options := localeGraphQLOptions(t)
	options.Auth, err = application.NewAuth(provisionVerifiedSession(fixture.verified), postgres.NewUserReader(pool))
	require.NoError(t, err)

	options.SessionBudget = func(netip.Addr, time.Time) bool { return true }
	options.Provisioning = fixture.service
	options.JobBudget = func(netip.Addr, time.Time) bool { return true }
	handler, err := graphql.NewHandler(application.NewLocales(postgres.NewLocaleReader(pool)), options)
	require.NoError(t, err)

	first := provisionGraphQLRequest(t, handler, "new@example.test")
	require.Equal(t, "ProvisionAccepted", first.Type)
	receipt, err := identifier.Parse(first.JobID)
	require.NoError(t, err)
	assert.True(t, receipt.IsV7())
	assert.Equal(t, receipt, observedCommitReceipt(ctx, t, fixture, true))
	assert.Equal(t, first, provisionGraphQLRequest(t, handler, "NEW@example.test"))

	conflict := provisionGraphQLRequest(t, handler, "changed@example.test")
	assert.Equal(t, "CommandConflict", conflict.Type)
	assert.Equal(t, "COMMAND_CONFLICT", conflict.Code)
	assert.Empty(t, conflict.JobID)

	invalid := provisionGraphQLRequest(t, handler, "bad..address@example.test")
	assert.Equal(t, "ProvisionInvalidInput", invalid.Type)
	assert.Equal(t, "EMAIL", invalid.Field)
	assert.Empty(t, invalid.JobID)

	fixture.assertCounts(t, 1)
}

func provisionGraphQLRequest(t *testing.T, handler *graphql.Handler, email string) provisionGraphQLResult {
	t.Helper()

	const query = `mutation { provisionIdentity(input: {commandId: %q, email: %q, role: EDITOR}) {
		typename: __typename ... on ProvisionAccepted { jobId } ... on CommandConflict { code }
		... on ProvisionInvalidInput { field }
	} }`

	body, err := json.Marshal(struct {
		Query string `json:"query"`
	}{Query: fmt.Sprintf(query, acceptanceCommandID, email)})
	require.NoError(t, err)

	request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/graphql", strings.NewReader(string(body)))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Authorization", "Bearer "+rand.Text())

	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	require.Equal(t, http.StatusOK, response.Code)
	assert.NotContains(t, response.Body.String(), email)

	var decoded struct {
		Data struct {
			ProvisionIdentity provisionGraphQLResult `json:"provisionIdentity"`
		} `json:"data"`
		Errors []json.RawMessage `json:"errors"`
	}

	require.NoError(t, json.Unmarshal(response.Body.Bytes(), &decoded))
	require.Empty(t, decoded.Errors)

	return decoded.Data.ProvisionIdentity
}
