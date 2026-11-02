//go:build integration

package postgres_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/identity"
	"github.com/RevoTale/cms-go/internal/core/jobs"
)

func TestIdentityJobApplyConcurrentResultsCreateOneUser(t *testing.T) {
	t.Parallel()

	fixture := newProvisionApplyFixture(t, 30*time.Second)

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	results := make(chan jobFenceResult, 20)
	start := make(chan struct{})

	var workers sync.WaitGroup

	for range cap(results) {
		manager := postgres.NewJobLeaseManager(localeConnection(t))

		workers.Go(func() {
			<-start

			applied, err := manager.ApplyProvision(ctx, fixture.lease, fixture.input, fixture.remoteID)
			results <- jobFenceResult{granted: applied, err: err}
		})
	}

	close(start)
	workers.Wait()
	close(results)

	successful := 0

	for result := range results {
		require.NoError(t, result.err)

		if result.granted {
			successful++
		}
	}

	assert.Equal(t, 1, successful)
	assertProvisionMappingCount(t, fixture, 1)
}

func TestIdentityJobApplyRequiresExactCommandFacts(t *testing.T) {
	t.Parallel()

	fixture := newProvisionApplyFixture(t, 30*time.Second)
	otherEmail, err := identity.ParseEmail("other-" + fixture.remoteID.String() + "@example.test")
	require.NoError(t, err)

	for _, alter := range []func(*jobs.ProvisionIdentityInput){
		func(input *jobs.ProvisionIdentityInput) { input.CommandID = fixture.remoteID },
		func(input *jobs.ProvisionIdentityInput) { input.Email = otherEmail },
		func(input *jobs.ProvisionIdentityInput) { input.Role = identity.Owner },
	} {
		input := fixture.input
		alter(&input)
		applied, applyErr := postgres.NewJobLeaseManager(fixture.connection).ApplyProvision(
			t.Context(), fixture.lease, input, fixture.remoteID)
		require.NoError(t, applyErr)
		assert.False(t, applied)
	}

	assertProvisionMappingCount(t, fixture, 0)
}

func TestIdentityJobApplyRequiresExactLease(t *testing.T) {
	t.Parallel()

	fixture := newProvisionApplyFixture(t, 30*time.Second)

	for _, alter := range []func(*jobs.LeaseSnapshot){
		func(value *jobs.LeaseSnapshot) { value.OwnerID = value.JobID },
		func(value *jobs.LeaseSnapshot) { value.JobID = value.OwnerID },
		func(value *jobs.LeaseSnapshot) { value.Attempt++ },
		func(value *jobs.LeaseSnapshot) { value.Kind = jobs.DeactivateIdentity },
	} {
		snapshot := fixture.lease.Snapshot()
		alter(&snapshot)
		other, err := jobs.NewLease(snapshot)
		require.NoError(t, err)
		applied, err := postgres.NewJobLeaseManager(fixture.connection).ApplyProvision(
			t.Context(), other, fixture.input, fixture.remoteID)
		require.NoError(t, err)
		assert.False(t, applied)
	}

	assertProvisionMappingCount(t, fixture, 0)
}

func TestIdentityJobApplyRejectsInvalidInputAndCallerTransaction(t *testing.T) {
	t.Parallel()

	fixture := newProvisionApplyFixture(t, 30*time.Second)
	manager := postgres.NewJobLeaseManager(fixture.connection)
	applied, err := manager.ApplyProvision(t.Context(), jobs.Lease{}, fixture.input, fixture.remoteID)
	require.Error(t, err)
	assert.False(t, applied)
	applied, err = manager.ApplyProvision(t.Context(), fixture.lease, fixture.input, identifier.ID{})
	require.Error(t, err)
	assert.False(t, applied)

	invalid := fixture.input
	invalid.Role = 0
	applied, err = manager.ApplyProvision(t.Context(), fixture.lease, invalid, fixture.remoteID)
	require.Error(t, err)
	assert.False(t, applied)
	applied, err = postgres.NewJobLeaseManager(nil).ApplyProvision(
		t.Context(), fixture.lease, fixture.input, fixture.remoteID)
	require.Error(t, err)
	assert.False(t, applied)

	transaction, err := fixture.connection.Begin(t.Context())
	require.NoError(t, err)
	cleanupIdentityApplyTransaction(t, transaction)
	applied, err = manager.ApplyProvision(t.Context(), fixture.lease, fixture.input, fixture.remoteID)
	require.Error(t, err)
	assert.False(t, applied)
	require.NoError(t, transaction.Rollback(t.Context()))

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	applied, err = manager.ApplyProvision(ctx, fixture.lease, fixture.input, fixture.remoteID)
	require.ErrorIs(t, err, context.Canceled)
	assert.False(t, applied)
	assertProvisionMappingCount(t, fixture, 0)
}
