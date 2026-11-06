//go:build integration

package postgres_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/identity"
)

func TestProvisionStoreCommitTransportLossRecoversSameKey(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name      string
		mode      commitFaultMode
		committed bool
	}{
		{"before commit reaches server", cutBeforeCommit, false},
		{"after server commit before client acknowledgment", cutCommitAcknowledgment, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
			defer cancel()

			role := newAPIRoleFixture(t)
			pool, trace := newCommitFaultPool(ctx, t, role, test.mode)
			fixture := restrictedProvisionFixture(ctx, t, role, pool)

			var backend int32

			err := pool.QueryRow(ctx, "SELECT pg_backend_pid()").Scan(&backend)
			require.NoError(t, err)
			require.Positive(t, backend)
			request := provisionStoreRequest(t, acceptanceCommandID, "new@example.test", identity.Editor)
			receipt, err := fixture.service.Provision(ctx, fixture.scope(ctx, t), request)
			require.ErrorIs(t, err, application.ErrProvisionUnavailable)
			assert.False(t, receipt.Valid(), "an uncertain commit must never expose an invented accepted receipt")
			pool.Close()
			waitCommitBackendExit(ctx, t, fixture, backend)

			socket := trace.Load()
			require.NotNil(t, socket)
			assert.True(t, socket.requested.Load())
			assert.True(t, socket.cut.Load())
			assert.Equal(t, "[owned commit fault connection]", fmt.Sprintf("%v", socket))
			assert.Equal(t, "[owned commit fault connection]", fmt.Sprintf("%#v", socket))
			assert.Equal(t, test.committed, socket.serverCommitted.Load())

			expected := 0

			if test.committed {
				expected = 1
			}

			fixture.assertCounts(t, expected)
			accepted := observedCommitReceipt(ctx, t, fixture, test.committed)

			direct, err := postgres.Open(ctx, role.address, 2)
			require.NoError(t, err)
			t.Cleanup(direct.Close)

			fixture.pool = direct
			fixture.store = postgres.NewProvisionStore(direct)
			fixture.service, err = application.NewProvisioning(fixture.store)
			require.NoError(t, err)
			recovered, err := fixture.service.Provision(ctx, fixture.scope(ctx, t), request)
			require.NoError(t, err)
			require.True(t, recovered.IsV7())

			if test.committed {
				assert.Equal(t, accepted, recovered)
			}

			replayed, err := fixture.service.Provision(ctx, fixture.scope(ctx, t), request)
			require.NoError(t, err)
			assert.Equal(t, recovered, replayed)
			fixture.assertCounts(t, 1)
		})
	}
}

func observedCommitReceipt(
	ctx context.Context, t *testing.T, fixture provisionStoreFixture, committed bool,
) identifier.ID {
	t.Helper()

	if !committed {
		return identifier.ID{}
	}

	var text string

	err := fixture.database.connection.QueryRow(ctx,
		"SELECT result_job_id::text FROM idempotency_keys WHERE actor_id = $1 AND command_id = $2",
		acceptanceActorID, acceptanceCommandID).Scan(&text)
	require.NoError(t, err)
	result, err := identifier.Parse(text)
	require.NoError(t, err)
	require.True(t, result.IsV7())

	return result
}

func TestCommitFaultPassThroughConfirmsRealCommit(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()

	role := newAPIRoleFixture(t)
	pool, trace := newCommitFaultPool(ctx, t, role, passCommit)
	fixture := restrictedProvisionFixture(ctx, t, role, pool)
	request := provisionStoreRequest(t, acceptanceCommandID, "new@example.test", identity.Owner)
	receipt, err := fixture.service.Provision(ctx, fixture.scope(ctx, t), request)
	require.NoError(t, err)
	require.True(t, receipt.IsV7())

	socket := trace.Load()
	require.NotNil(t, socket)
	assert.True(t, socket.requested.Load())
	assert.True(t, socket.serverCommitted.Load())
	assert.False(t, socket.cut.Load())
	assert.Equal(t, receipt, observedCommitReceipt(ctx, t, fixture, true))
	fixture.assertCounts(t, 1)
}

func waitCommitBackendExit(
	ctx context.Context, t *testing.T, fixture provisionStoreFixture, backend int32,
) {
	t.Helper()

	probe, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()

	ticker := time.NewTicker(5 * time.Millisecond)
	defer ticker.Stop()

	for {
		var gone bool

		err := fixture.database.connection.QueryRow(probe,
			"SELECT NOT EXISTS (SELECT 1 FROM pg_stat_activity WHERE pid = $1 AND datname = current_database())",
			backend).Scan(&gone)
		require.NoError(t, err)

		if gone {
			return
		}

		select {
		case <-ticker.C:
		case <-probe.Done():
			require.FailNow(t, "the owned cut TCP backend did not exit")
		}
	}
}
