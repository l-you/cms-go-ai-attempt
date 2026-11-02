//go:build integration

package ory_test

import (
	"os/exec"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/jobs"
)

func killWorkerProcess(t *testing.T, process *nativeWorkerProcess) {
	t.Helper()

	require.NoError(t, process.command.Process.Kill())

	select {
	case <-process.done:
	case <-time.After(fixtureCleanupTimeout):
		t.Fatal("SIGKILL worker was not reaped")
	}

	var exitError *exec.ExitError

	require.ErrorAs(t, process.waitError, &exitError)
	status, valid := exitError.Sys().(syscall.WaitStatus)
	require.True(t, valid)
	require.True(t, status.Signaled())
	assert.Equal(t, syscall.SIGKILL, status.Signal())
	assert.False(t, process.logs.contains("worker.stopped"))
}

func crashedWorkerLease(t *testing.T, fixture *oryFixture, jobID string) jobs.Lease {
	t.Helper()

	var (
		owner   string
		expiry  time.Time
		attempt int32
	)

	err := fixture.database.admin.QueryRow(t.Context(),
		"SELECT lease_owner::text, lease_expires_at, attempt_count FROM jobs WHERE id = $1 AND job_state = 2",
		jobID).Scan(&owner, &expiry, &attempt)
	require.NoError(t, err)
	require.EqualValues(t, 1, attempt)

	id, err := identifier.Parse(jobID)
	require.NoError(t, err)
	ownerID, err := identifier.Parse(owner)
	require.NoError(t, err)
	lease, err := jobs.NewLease(jobs.LeaseSnapshot{
		JobID: id, OwnerID: ownerID, Kind: jobs.ProvisionIdentity, Attempt: attempt,
		GrantedAt: expiry.Add(-900 * time.Millisecond), ExpiresAt: expiry,
	})
	require.NoError(t, err)

	return lease
}

func assertStaleProcessLease(t *testing.T, address string, lease jobs.Lease) {
	t.Helper()

	manager := postgres.NewJobLeaseManager(workerFixtureConnection(t, address))
	grant, err := jobs.NewLeaseDuration(900 * time.Millisecond)
	require.NoError(t, err)
	_, applied, err := manager.Heartbeat(t.Context(), lease, grant)
	require.NoError(t, err)
	assert.False(t, applied)
	applied, err = manager.MarkDispatched(t.Context(), lease)
	require.NoError(t, err)
	assert.False(t, applied)
	applied, err = manager.Succeed(t.Context(), lease)
	require.NoError(t, err)
	assert.False(t, applied)
}

func assertWorkerCrashHistory(t *testing.T, fixture *oryFixture, jobID string, dispatched bool) {
	t.Helper()

	query := "SELECT old.outcome = 4 AND old.error_class = 1 AND old.dispatched_at IS NULL " +
		"AND old.finished_at = current.started_at AND old.finished_at >= old.lease_expires_at " +
		"AND old.lease_owner <> current.lease_owner AND current.outcome = 3 " +
		"AND (SELECT count(*) FROM job_attempts WHERE job_id = old.job_id) = 2 " +
		"FROM job_attempts old JOIN job_attempts current ON current.job_id = old.job_id " +
		"AND current.attempt_number = 2 WHERE old.job_id = $1 AND old.attempt_number = 1"
	if dispatched {
		query = "SELECT job.job_state = 6 AND job.error_class = 1 AND job.attempt_count = 1 " +
			"AND job.lease_owner IS NULL AND attempt.outcome = 6 AND attempt.error_class = 1 " +
			"AND attempt.dispatched_at IS NOT NULL AND attempt.finished_at = job.finished_at " +
			"AND attempt.finished_at >= attempt.lease_expires_at " +
			"AND (SELECT count(*) FROM job_attempts WHERE job_id = job.id) = 1 " +
			"FROM jobs job JOIN job_attempts attempt ON attempt.job_id = job.id WHERE job.id = $1"
	}

	var exact bool

	err := fixture.database.admin.QueryRow(t.Context(), query, jobID).Scan(&exact)
	require.NoError(t, err)
	assert.True(t, exact, "actual restart must retain exact expired attempt history")
}

func assertReclaimedProcessLeaseActive(t *testing.T, fixture *oryFixture, prior jobs.Lease) {
	t.Helper()

	var active bool

	err := fixture.database.admin.QueryRow(t.Context(),
		"SELECT job.job_state = 2 AND job.attempt_count = 2 AND job.lease_owner <> $2::uuid "+
			"AND job.lease_expires_at > clock_timestamp() AND head.lease_owner = job.lease_owner "+
			"AND head.outcome IS NULL AND head.dispatched_at IS NULL "+
			"AND (SELECT count(*) FROM job_attempts WHERE job_id = job.id) = 2 "+
			"FROM jobs job JOIN job_attempts head ON head.job_id = job.id AND head.attempt_number = 2 "+
			"WHERE job.id = $1", prior.Snapshot().JobID.String(), prior.Snapshot().OwnerID.String()).Scan(&active)
	require.NoError(t, err)
	assert.True(t, active, "stale probes must preserve a fresh active reclaimed owner")
}
