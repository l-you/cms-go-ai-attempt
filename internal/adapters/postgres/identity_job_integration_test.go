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
	"github.com/RevoTale/cms-go/internal/core/identity"
	"github.com/RevoTale/cms-go/internal/core/jobs"
)

func TestIdentityJobReadsTypedProvisionInput(t *testing.T) {
	t.Parallel()

	connection, jobID := committedIdentityJob(t)
	duration, err := jobs.NewLeaseDuration(30 * time.Second)
	require.NoError(t, err)
	lease, found, err := postgres.NewJobClaimer(connection).Claim(t.Context(), jobs.ProvisionIdentity, duration)
	require.NoError(t, err)
	require.True(t, found)
	command, found, err := postgres.NewJobLeaseManager(connection).ReadIdentity(t.Context(), lease)
	require.NoError(t, err)
	require.True(t, found)
	assert.Equal(t, jobs.ProvisionIdentity, command.Kind())
	input, present := command.Provision()
	require.True(t, present)
	assert.Equal(t, identity.Editor, input.Role)

	var commandID, email string

	err = connection.QueryRow(t.Context(),
		"SELECT payload->>'commandId', payload->>'email' FROM jobs WHERE id = $1",
		jobID).Scan(&commandID, &email)
	require.NoError(t, err)
	assert.Equal(t, commandID, input.CommandID.String())
	assert.Equal(t, email, input.Email.String())
}

func TestIdentityJobReadsTypedDeactivationInput(t *testing.T) {
	t.Parallel()

	connection, _ := committedIdentityJob(t)
	_, identityID := committedDeactivationJob(t, connection)
	duration, err := jobs.NewLeaseDuration(30 * time.Second)
	require.NoError(t, err)
	lease, found, err := postgres.NewJobClaimer(connection).Claim(t.Context(), jobs.DeactivateIdentity, duration)
	require.NoError(t, err)
	require.True(t, found)
	command, found, err := postgres.NewJobLeaseManager(connection).ReadIdentity(t.Context(), lease)
	require.NoError(t, err)
	require.True(t, found)
	assert.Equal(t, jobs.DeactivateIdentity, command.Kind())
	target, present := command.Deactivate()
	require.True(t, present)
	assert.Equal(t, identityID, target.String())
	assert.False(t, target.IsV7(), "external Ory UUIDv4 must not be rejected as a CMS-owned ID")

	_, present = command.Provision()
	assert.False(t, present)
}

func TestIdentityJobReadNeverGrantsExpiredDispatch(t *testing.T) {
	t.Parallel()

	connection, _ := committedIdentityJob(t)
	short, err := jobs.NewLeaseDuration(30 * time.Millisecond)
	require.NoError(t, err)

	claimer := postgres.NewJobClaimer(connection)
	first, found, err := claimer.Claim(t.Context(), jobs.ProvisionIdentity, short)
	require.NoError(t, err)
	require.True(t, found)
	waitJobLeaseExpiry(t, connection, first)

	manager := postgres.NewJobLeaseManager(connection)
	_, found, err = manager.ReadIdentity(t.Context(), first)
	require.NoError(t, err)
	assert.True(t, found, "immutable input is readable, never proof of dispatch authority")
	marked, err := manager.MarkDispatched(t.Context(), first)
	require.NoError(t, err)
	assert.False(t, marked)

	duration, err := jobs.NewLeaseDuration(30 * time.Second)
	require.NoError(t, err)
	second, found, err := claimer.Claim(t.Context(), jobs.ProvisionIdentity, duration)
	require.NoError(t, err)
	require.True(t, found)
	_, found, err = manager.ReadIdentity(t.Context(), first)
	require.NoError(t, err)
	assert.False(t, found)
	_, found, err = manager.ReadIdentity(t.Context(), second)
	require.NoError(t, err)
	assert.True(t, found)
}

func TestIdentityJobReadRequiresValidUncanceledClaim(t *testing.T) {
	t.Parallel()

	checkJobFenceBoundary(t, identityJobReadOperation)
}

func TestIdentityJobReadRequiresMatchingClaim(t *testing.T) {
	t.Parallel()

	checkJobFenceTokens(t, identityJobReadOperation)
}

func TestIdentityJobRejectsInvalidPersistedMailbox(t *testing.T) {
	t.Parallel()

	connection, _ := committedIdentityJob(t)
	email := "invalid..dot@example.test"
	_, err := identity.ParseEmail(email)
	require.Error(t, err)

	jobID := identityJobFixtureID(t, connection)
	_, err = connection.Exec(t.Context(),
		"INSERT INTO jobs (id, job_kind, semantic_key, payload, priority) "+
			"VALUES ($1, 9, $2, jsonb_build_object('commandId', uuidv7()::text, 'email', $2::text, 'role', 2), 10)",
		jobID, email)
	require.NoError(t, err)
	duration, err := jobs.NewLeaseDuration(30 * time.Second)
	require.NoError(t, err)
	lease, found, err := postgres.NewJobClaimer(connection).Claim(t.Context(), jobs.ProvisionIdentity, duration)
	require.NoError(t, err)
	require.True(t, found)
	assert.Equal(t, jobID, lease.Snapshot().JobID.String())
	_, found, err = postgres.NewJobLeaseManager(connection).ReadIdentity(t.Context(), lease)
	require.Error(t, err)
	assert.False(t, found)
	assert.NotContains(t, err.Error(), email)

	var marked bool

	err = connection.QueryRow(t.Context(),
		"SELECT dispatched_at IS NOT NULL FROM job_attempts WHERE job_id = $1", jobID).Scan(&marked)
	require.NoError(t, err)
	assert.False(t, marked)
}

func TestIdentityJobRejectsUnsupportedKind(t *testing.T) {
	t.Parallel()

	connection, _ := committedIdentityJob(t)
	duration, err := jobs.NewLeaseDuration(30 * time.Second)
	require.NoError(t, err)
	lease, found, err := postgres.NewJobClaimer(connection).Claim(t.Context(), jobs.ProvisionIdentity, duration)
	require.NoError(t, err)
	require.True(t, found)

	snapshot := lease.Snapshot()
	snapshot.Kind = jobs.Translate
	other, err := jobs.NewLease(snapshot)
	require.NoError(t, err)
	_, found, err = postgres.NewJobLeaseManager(connection).ReadIdentity(t.Context(), other)
	require.Error(t, err)
	assert.False(t, found)
}

func identityJobReadOperation(manager *postgres.JobLeaseManager) jobFenceOperation {
	return func(ctx context.Context, lease jobs.Lease) (bool, error) {
		_, found, err := manager.ReadIdentity(ctx, lease)
		if err != nil {
			return false, fmt.Errorf("read identity input: %w", err)
		}

		return found, nil
	}
}
