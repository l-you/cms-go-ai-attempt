//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/identity"
)

var errCommitDial = errors.New("owned commit connection cannot reconnect")

func newCommitFaultPool(
	ctx context.Context, t *testing.T, role apiRoleFixture, mode commitFaultMode,
) (*pgxpool.Pool, *atomic.Pointer[commitFaultConnection]) {
	t.Helper()

	configuration, err := pgxpool.ParseConfig(role.address)
	require.NoError(t, err)
	require.Equal(t, role.role, configuration.ConnConfig.User)
	require.Equal(t, role.database.connection.Config().Database, configuration.ConnConfig.Database)
	require.True(t, strings.HasPrefix(configuration.ConnConfig.Database, "acceptance_fixture_"))

	// Protocol inspection is local fixture only; production TLS/configuration is unchanged.
	configuration.ConnConfig.TLSConfig = nil
	configuration.ConnConfig.Fallbacks = nil
	configuration.ConnConfig.ConnectTimeout = time.Second
	configuration.MaxConns, configuration.MinConns, configuration.MinIdleConns = 1, 0, 0
	dial := configuration.ConnConfig.DialFunc
	trace := &atomic.Pointer[commitFaultConnection]{}

	var dialed atomic.Bool

	configuration.ConnConfig.DialFunc = func(call context.Context, network, address string) (net.Conn, error) {
		if !dialed.CompareAndSwap(false, true) {
			return nil, errCommitDial
		}

		underlying, failure := dial(call, network, address)
		if failure != nil {
			return nil, fmt.Errorf("dial owned commit connection: %w", failure)
		}

		socket := &commitFaultConnection{
			Conn: underlying, mode: mode, reader: sync.Mutex{}, pending: nil,
			requested: atomic.Bool{}, serverCommitted: atomic.Bool{}, cut: atomic.Bool{},
		}
		trace.Store(socket)

		return socket, nil
	}
	pool, err := pgxpool.NewWithConfig(ctx, configuration)
	require.NoError(t, err)
	t.Cleanup(pool.Close)
	require.NoError(t, pool.Ping(ctx))
	require.NoError(t, postgres.NewAPIReadiness(pool).Ready(ctx))

	return pool, trace
}

func restrictedProvisionFixture(
	ctx context.Context, t *testing.T, role apiRoleFixture, pool *pgxpool.Pool,
) provisionStoreFixture {
	t.Helper()

	_, err := role.database.connection.Exec(ctx, userFixtureSQL)
	require.NoError(t, err)
	_, err = role.database.connection.Exec(ctx, "UPDATE cms_users SET user_role = 1")
	require.NoError(t, err)

	store := postgres.NewProvisionStore(pool)
	service, err := application.NewProvisioning(store)
	require.NoError(t, err)
	external, err := identifier.Parse("880052ae-d32c-4b56-b82d-0dc711080910")
	require.NoError(t, err)
	email, err := identity.ParseEmail("editor@example.test")
	require.NoError(t, err)

	return provisionStoreFixture{
		database: role.database, pool: pool, store: store, service: service,
		verified: application.VerifiedIdentity{ID: external, Email: email},
	}
}
