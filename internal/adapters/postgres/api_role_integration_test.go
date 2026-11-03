//go:build integration

package postgres_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/identity"
)

func TestAPIRoleCommitsProvisionAndStableReplay(t *testing.T) {
	t.Parallel()

	role := newAPIRoleFixture(t)

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	require.NoError(t, postgres.NewAPIReadiness(role.connection).Ready(ctx))
	_, err := role.database.connection.Exec(ctx, userFixtureSQL)
	require.NoError(t, err)
	_, err = role.database.connection.Exec(ctx, "UPDATE cms_users SET user_role = 1")
	require.NoError(t, err)
	pool, err := postgres.Open(ctx, role.address, 2)
	require.NoError(t, err)
	t.Cleanup(pool.Close)

	store := postgres.NewProvisionStore(pool)
	service, err := application.NewProvisioning(store)
	require.NoError(t, err)
	external, err := identifier.Parse("880052ae-d32c-4b56-b82d-0dc711080910")
	require.NoError(t, err)
	email, err := identity.ParseEmail("editor@example.test")
	require.NoError(t, err)

	fixture := provisionStoreFixture{
		database: role.database, pool: pool, store: store, service: service,
		verified: application.VerifiedIdentity{ID: external, Email: email},
	}
	request := provisionStoreRequest(t, acceptanceCommandID, "new@example.test", identity.Editor)
	first, err := service.Provision(ctx, fixture.scope(ctx, t), request)
	require.NoError(t, err)
	require.True(t, first.IsV7())
	repeated, err := service.Provision(ctx, fixture.scope(ctx, t), request)
	require.NoError(t, err)
	assert.Equal(t, first, repeated)
	fixture.assertCounts(t, 1)

	locales, err := postgres.NewLocaleReader(pool).List(ctx)
	require.NoError(t, err)
	assert.Len(t, locales, 8)
	require.NoError(t, postgres.NewAPIReadiness(role.connection).Ready(ctx))
}
