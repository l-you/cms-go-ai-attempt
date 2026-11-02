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

func TestJobQuarantineNativeAcceptedIdentityIsNotReplayed(t *testing.T) {
	t.Parallel()

	fixture := startOryFixture(t)
	work := fixture.provisionWorkFor(t, 500*time.Millisecond)
	origin, calls := nativeReplyLossOrigin(t, fixture.adminURL, false)
	executionErr := identityExecutor(t, work.connection, origin).Execute(t.Context(), work.lease)
	require.Error(t, executionErr)
	assert.EqualValues(t, 1, calls.creates.Load())
	assert.EqualValues(t, 2, calls.dropped.Load())

	remote, found, err := directNativeOutcomeDirectory(t, fixture).Find(
		t.Context(), work.input.CommandID, work.input.Email)
	require.NoError(t, err)
	require.True(t, found, "actual native creation occurred despite lost replies")
	_, found, err = postgres.NewUserReader(fixture.database.admin).Find(t.Context(), remote)
	require.NoError(t, err)
	assert.False(t, found)

	require.Eventually(t, func() bool {
		var expired bool

		queryErr := fixture.database.admin.QueryRow(t.Context(),
			"SELECT clock_timestamp() >= lease_expires_at FROM jobs WHERE id = $1",
			work.lease.Snapshot().JobID.String()).Scan(&expired)

		return queryErr == nil && expired
	}, fixtureCleanupTimeout, fixturePollInterval)

	applied, err := postgres.NewJobLeaseManager(work.connection).QuarantineExpired(t.Context(), jobs.ProvisionIdentity)
	require.NoError(t, err)
	require.True(t, applied)

	var unknown bool

	err = fixture.database.admin.QueryRow(t.Context(),
		"SELECT job.job_state = 6 AND job.error_class = 1 AND job.attempt_count = 1 "+
			"AND attempt.outcome = 6 AND attempt.error_class = 1 AND attempt.dispatched_at IS NOT NULL "+
			"AND job.finished_at = attempt.finished_at AND attempt.finished_at >= attempt.lease_expires_at "+
			"FROM jobs job JOIN job_attempts attempt ON attempt.job_id = job.id WHERE job.id = $1",
		work.lease.Snapshot().JobID.String()).Scan(&unknown)
	require.NoError(t, err)
	assert.True(t, unknown)
	assertNativeOutcomeNotClaimable(t, work)
	assert.EqualValues(t, 1, calls.creates.Load(), "quarantine must never replay the accepted provider effect")
}

func TestJobQuarantineIsDeniedToActualAPIRole(t *testing.T) {
	t.Parallel()

	database := createFixtureDatabase(t)
	connection, err := pgx.Connect(t.Context(), database.apiURL)
	require.NoError(t, err)
	t.Cleanup(func() {
		ctx, cancel := cleanupContext(t)
		defer cancel()

		assert.NoError(t, connection.Close(ctx))
	})

	applied, err := postgres.NewJobLeaseManager(connection).QuarantineExpired(t.Context(), jobs.ProvisionIdentity)
	require.Error(t, err)
	assert.False(t, applied)

	var denied *pgconn.PgError

	require.ErrorAs(t, err, &denied)
	assert.Equal(t, "42501", denied.Code)
}
