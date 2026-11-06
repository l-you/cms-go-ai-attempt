//go:build integration

package postgres_test

import (
	"context"
	"crypto/rand"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/identity"
)

type provisionStoreFixture struct {
	database acceptanceDatabaseFixture
	pool     *pgxpool.Pool
	store    *postgres.ProvisionStore
	service  *application.Provisioning
	verified application.VerifiedIdentity
}

// This SQL-boundary fixture supplies verified session facts, not an Ory protocol proof.
type provisionVerifiedSession application.VerifiedIdentity

func (session provisionVerifiedSession) Verify(
	_ context.Context, _ application.Credential,
) (application.VerifiedIdentity, error) {
	return application.VerifiedIdentity(session), nil
}

func newProvisionStoreFixture(t *testing.T) provisionStoreFixture {
	t.Helper()

	database := newAcceptanceDatabaseFixture(t)

	return newProvisionStoreFixtureAt(t, database, database.address)
}

func newProvisionStoreFixtureAt(
	t *testing.T, database acceptanceDatabaseFixture, address string,
) provisionStoreFixture {
	t.Helper()

	_, err := database.connection.Exec(t.Context(), userFixtureSQL)
	require.NoError(t, err)
	_, err = database.connection.Exec(t.Context(), "UPDATE cms_users SET user_role = 1")
	require.NoError(t, err)

	pool, err := postgres.Open(t.Context(), address, 20)
	require.NoError(t, err)
	t.Cleanup(pool.Close)

	store := postgres.NewProvisionStore(pool)
	service, err := application.NewProvisioning(store)
	require.NoError(t, err)
	external, err := identifier.Parse("880052ae-d32c-4b56-b82d-0dc711080910")
	require.NoError(t, err)
	email, err := identity.ParseEmail("editor@example.test")
	require.NoError(t, err)

	return provisionStoreFixture{
		database: database, pool: pool, store: store, service: service,
		verified: application.VerifiedIdentity{ID: external, Email: email},
	}
}

func (fixture provisionStoreFixture) scope(ctx context.Context, t *testing.T) *application.AuthScope {
	t.Helper()

	auth, err := application.NewAuth(provisionVerifiedSession(fixture.verified), postgres.NewUserReader(fixture.pool))
	require.NoError(t, err)
	credential, err := application.NewBearerCredential(rand.Text())
	require.NoError(t, err)
	scope, err := application.NewAuthScope(ctx, auth, credential,
		application.AuditContext{RequestID: "owned-provision-request"})
	require.NoError(t, err)

	return scope
}

func provisionStoreRequest(t *testing.T, command, email string, role identity.Role) identity.ProvisionRequest {
	t.Helper()

	commandID, err := identifier.Parse(command)
	require.NoError(t, err)
	request, err := identity.NewProvisionRequest(commandID, email, role)
	require.NoError(t, err)

	return request
}

func (fixture provisionStoreFixture) assertCounts(t *testing.T, expected int) {
	t.Helper()

	var keys, jobs, audits int

	ctx, cancel := context.WithTimeout(context.WithoutCancel(t.Context()), time.Second)
	defer cancel()

	err := fixture.database.connection.QueryRow(ctx,
		"SELECT (SELECT count(*) FROM idempotency_keys), (SELECT count(*) FROM jobs), "+
			"(SELECT count(*) FROM audit_events)").Scan(&keys, &jobs, &audits)
	require.NoError(t, err)
	assert.Equal(t, expected, keys)
	assert.Equal(t, expected, jobs)
	assert.Equal(t, expected, audits)
}
