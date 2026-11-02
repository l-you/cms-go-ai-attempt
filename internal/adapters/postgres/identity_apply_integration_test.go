//go:build integration

package postgres_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres"
	"github.com/RevoTale/cms-go/internal/core/jobs"
)

func TestIdentityJobApplyCommitsMappingAndRetainedSuccessOnce(t *testing.T) {
	t.Parallel()

	fixture := newProvisionApplyFixture(t, 30*time.Second)
	manager := postgres.NewJobLeaseManager(fixture.connection)
	applied, err := manager.ApplyProvision(t.Context(), fixture.lease, fixture.input, fixture.remoteID)
	require.NoError(t, err)
	require.True(t, applied)

	observer := localeConnection(t)
	user, found, err := postgres.NewUserReader(observer).Find(t.Context(), fixture.remoteID)
	require.NoError(t, err)
	require.True(t, found)
	assert.True(t, user.ID().IsV7())
	assert.Equal(t, fixture.input.Email, user.Email())
	assert.Equal(t, fixture.input.Role, user.Role())
	assert.True(t, user.Active())

	var state, outcome int16

	err = observer.QueryRow(t.Context(),
		"SELECT job.job_state, attempt.outcome FROM jobs job JOIN job_attempts attempt "+
			"ON attempt.job_id = job.id AND attempt.attempt_number = job.attempt_count WHERE job.id = $1",
		fixture.jobID).Scan(&state, &outcome)
	require.NoError(t, err)
	assert.EqualValues(t, jobs.Succeeded, state)
	assert.EqualValues(t, jobs.Succeeded, outcome)
	applied, err = manager.ApplyProvision(t.Context(), fixture.lease, fixture.input, fixture.remoteID)
	require.NoError(t, err)
	assert.False(t, applied)
	assertProvisionMappingCount(t, fixture, 1)
}

func TestIdentityJobApplyRejectsExpiredAndReclaimedOwner(t *testing.T) {
	t.Parallel()

	fixture := newProvisionApplyFixture(t, 30*time.Millisecond)
	waitJobLeaseExpiry(t, fixture.connection, fixture.lease)

	manager := postgres.NewJobLeaseManager(fixture.connection)
	applied, err := manager.ApplyProvision(t.Context(), fixture.lease, fixture.input, fixture.remoteID)
	require.NoError(t, err)
	assert.False(t, applied)
	assertProvisionMappingCount(t, fixture, 0)

	duration, err := jobs.NewLeaseDuration(30 * time.Second)
	require.NoError(t, err)
	second, found, err := postgres.NewJobClaimer(fixture.connection).Claim(t.Context(), jobs.ProvisionIdentity, duration)
	require.NoError(t, err)
	require.True(t, found)
	applied, err = manager.ApplyProvision(t.Context(), fixture.lease, fixture.input, fixture.remoteID)
	require.NoError(t, err)
	assert.False(t, applied)
	applied, err = manager.ApplyProvision(t.Context(), second, fixture.input, fixture.remoteID)
	require.NoError(t, err)
	assert.True(t, applied)
	assertProvisionMappingCount(t, fixture, 1)
}
