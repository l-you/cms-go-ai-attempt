//go:build integration

package postgres_test

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/jobs"
)

type provisionApplyFixture struct {
	connection *pgx.Conn
	jobID      string
	lease      jobs.Lease
	input      jobs.ProvisionIdentityInput
	remoteID   identifier.ID
}

func newProvisionApplyFixture(t *testing.T, duration time.Duration) provisionApplyFixture {
	t.Helper()

	connection, jobID := committedIdentityJob(t)
	grant, err := jobs.NewLeaseDuration(duration)
	require.NoError(t, err)
	lease, found, err := postgres.NewJobClaimer(connection).Claim(t.Context(), jobs.ProvisionIdentity, grant)
	require.NoError(t, err)
	require.True(t, found)
	command, found, err := postgres.NewJobLeaseManager(connection).ReadIdentity(t.Context(), lease)
	require.NoError(t, err)
	require.True(t, found)

	input, present := command.Provision()
	require.True(t, present)

	var external string

	err = connection.QueryRow(t.Context(), "SELECT gen_random_uuid()::text").Scan(&external)
	require.NoError(t, err)
	remoteID, err := identifier.Parse(external)
	require.NoError(t, err)
	t.Cleanup(func() {
		cleanup, stop := context.WithTimeout(context.WithoutCancel(t.Context()), time.Second)
		defer stop()

		_, cleanupErr := connection.Exec(cleanup,
			"DELETE FROM cms_users WHERE ory_identity_id = $1 AND email = $2", external, input.Email.String())
		assert.NoError(t, cleanupErr)
	})

	return provisionApplyFixture{
		connection: connection, jobID: jobID, lease: lease, input: input, remoteID: remoteID,
	}
}

func assertProvisionMappingCount(t *testing.T, fixture provisionApplyFixture, expected int) {
	t.Helper()

	var count int

	err := fixture.connection.QueryRow(t.Context(),
		"SELECT count(*) FROM cms_users WHERE ory_identity_id = $1", fixture.remoteID.String()).Scan(&count)
	require.NoError(t, err)
	assert.Equal(t, expected, count, "owned mapping count must match committed result authority")
}
