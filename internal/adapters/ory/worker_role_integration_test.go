//go:build integration

package ory_test

import (
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres"
	"github.com/RevoTale/cms-go/internal/core/jobs"
)

func TestIdentityWorkerRoleClaimsAndAppliesNativeMapping(t *testing.T) {
	t.Parallel()

	fixture := startOryFixture(t)
	fixture.lockLocalMappings(t)
	work := queuePollProvision(t, fixture)
	connection, err := pgx.Connect(t.Context(), privateWorkerFixtureURL(t))
	require.NoError(t, err)
	t.Cleanup(func() {
		ctx, cancel := cleanupContext(t)
		defer cancel()

		assert.NoError(t, connection.Close(ctx))
	})
	require.NoError(t, postgres.NewReadiness(connection).Ready(t.Context()))

	duration, err := jobs.NewLeaseDuration(30 * time.Second)
	require.NoError(t, err)
	lease, found, err := postgres.NewJobClaimer(connection).Claim(t.Context(), jobs.ProvisionIdentity, duration)
	require.NoError(t, err)
	require.True(t, found)

	manager := postgres.NewJobLeaseManager(connection)
	_, found, err = manager.ReadIdentity(t.Context(), lease)
	require.NoError(t, err)
	require.True(t, found)
	renewed, found, err := manager.Heartbeat(t.Context(), lease, duration)
	require.NoError(t, err)
	require.True(t, found)
	require.NoError(t, identityExecutor(t, connection, fixture.adminURL).Execute(t.Context(), renewed))
	assertPollProvisioned(t, fixture, work, 1)

	_, err = connection.Exec(t.Context(), "UPDATE job_attempts SET outcome = 4 WHERE job_id = $1", work.id)

	var immutable *pgconn.PgError

	require.ErrorAs(t, err, &immutable)
	assert.Equal(t, "23514", immutable.Code)
}
