//go:build integration

package ory_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres"
	"github.com/RevoTale/cms-go/internal/core/jobs"
)

func TestIdentityWorkerCrashBeforeDispatchReclaimsWithoutDuplicateEffect(t *testing.T) {
	t.Parallel()

	fixture := startOryFixture(t)
	fixture.lockLocalMappings(t)
	origin, calls := workerCrashOrigin(t, fixture.adminURL, false)
	address := privateWorkerFixtureURL(t)
	process := startWorkerProcess(t, address, origin, "CMS_WORKER_LEASE=900ms")
	waitWorkerReady(t, process)
	work := queuePollProvision(t, fixture)
	waitWorkerCrashBoundary(t, calls)
	lease := crashedWorkerLease(t, fixture, work.id)
	killWorkerProcess(t, process)
	assert.Zero(t, calls.creates.Load())

	restarted := startWorkerProcess(t, address, origin, "CMS_WORKER_LEASE=900ms")
	waitWorkerReady(t, restarted)

	select {
	case <-calls.resumed:
	case <-time.After(fixtureCleanupTimeout):
		t.Fatal("reclaimed attempt did not reach active provider boundary")
	}

	assertReclaimedProcessLeaseActive(t, fixture, lease)
	assertStaleProcessLease(t, address, lease)
	assertReclaimedProcessLeaseActive(t, fixture, lease)
	close(calls.release)

	waitPollState(t, fixture, work.id, jobs.Succeeded)
	assertPollProvisioned(t, fixture, work, 2)
	assertWorkerCrashHistory(t, fixture, work.id, false)
	assertStaleProcessLease(t, address, lease)
	assert.EqualValues(t, 1, calls.creates.Load())
	require.NoError(t, restarted.stop(t))
}

func TestIdentityWorkerCrashAfterAcceptedCreateQuarantinesWithoutReplay(t *testing.T) {
	t.Parallel()

	fixture := startOryFixture(t)
	fixture.lockLocalMappings(t)
	origin, calls := workerCrashOrigin(t, fixture.adminURL, true)
	address := privateWorkerFixtureURL(t)
	process := startWorkerProcess(t, address, origin, "CMS_WORKER_LEASE=900ms")
	waitWorkerReady(t, process)
	work := queuePollProvision(t, fixture)
	waitWorkerCrashBoundary(t, calls)
	lease := crashedWorkerLease(t, fixture, work.id)
	killWorkerProcess(t, process)

	remote, found, err := directNativeOutcomeDirectory(t, fixture).Find(
		t.Context(), work.input.CommandID, work.input.Email)
	require.NoError(t, err)
	require.True(t, found, "actual provider accepted Create before SIGKILL")

	restarted := startWorkerProcess(t, address, origin, "CMS_WORKER_LEASE=900ms")
	waitWorkerReady(t, restarted)
	waitPollState(t, fixture, work.id, jobs.OutcomeUnknown)
	assertWorkerCrashHistory(t, fixture, work.id, true)
	assertStaleProcessLease(t, address, lease)
	_, found, err = postgres.NewUserReader(fixture.database.admin).Find(t.Context(), remote)
	require.NoError(t, err)
	assert.False(t, found, "restart must not invent mapping from uncertain accepted effect")
	assert.EqualValues(t, 1, calls.creates.Load())
	require.NoError(t, restarted.stop(t))
}

func waitWorkerReady(t *testing.T, process *nativeWorkerProcess) {
	t.Helper()

	require.Eventually(t, func() bool { return process.logs.contains("worker.ready") },
		fixtureCleanupTimeout, fixturePollInterval)
}

func waitWorkerCrashBoundary(t *testing.T, fixture *workerCrashProxy) {
	t.Helper()

	select {
	case <-fixture.entered:
	case <-time.After(fixtureCleanupTimeout):
		t.Fatal("worker did not reach actual crash boundary")
	}
}
