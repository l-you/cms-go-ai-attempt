//go:build integration

package ory_test

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/ory/admin"
	"github.com/RevoTale/cms-go/internal/adapters/ory/session"
	"github.com/RevoTale/cms-go/internal/adapters/postgres"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/jobs"
)

func TestIdentityExecutionCreatesNativeIdentityAndCMSMapping(t *testing.T) {
	t.Parallel()

	fixture := startOryFixture(t)
	work := fixture.provisionWork(t)
	executor := identityExecutor(t, work.connection, fixture.adminURL)
	require.NoError(t, executor.Execute(t.Context(), work.lease))

	directory, err := admin.NewDirectory(fixture.adminURL, time.Second)
	require.NoError(t, err)
	t.Cleanup(directory.CloseIdleConnections)
	remoteID, found, err := directory.Find(t.Context(), work.input.CommandID, work.input.Email)
	require.NoError(t, err)
	require.True(t, found)
	user, found, err := postgres.NewUserReader(fixture.database.admin).Find(t.Context(), remoteID)
	require.NoError(t, err)
	require.True(t, found)
	assert.Equal(t, work.input.Email, user.Email())
	assert.Equal(t, work.input.Role, user.Role())
	assert.True(t, user.Active())

	var state, outcome int16

	var dispatched bool

	err = fixture.database.admin.QueryRow(t.Context(),
		"SELECT job.job_state, attempt.outcome, attempt.dispatched_at IS NOT NULL "+
			"FROM jobs job JOIN job_attempts attempt ON attempt.job_id = job.id "+
			"AND attempt.attempt_number = job.attempt_count WHERE job.id = $1",
		work.lease.Snapshot().JobID.String()).Scan(&state, &outcome, &dispatched)
	require.NoError(t, err)
	assert.EqualValues(t, jobs.Succeeded, state)
	assert.EqualValues(t, jobs.Succeeded, outcome)
	assert.True(t, dispatched)
}

func TestIdentityExecutionResolvesExistingNativeCommand(t *testing.T) {
	t.Parallel()

	fixture := startOryFixture(t)
	work := fixture.provisionWork(t)
	directory, err := admin.NewDirectory(fixture.adminURL, time.Second)
	require.NoError(t, err)
	t.Cleanup(directory.CloseIdleConnections)
	original, err := directory.Create(t.Context(), work.input.CommandID, work.input.Email)
	require.NoError(t, err)
	executor := identityExecutor(t, work.connection, fixture.adminURL)
	require.NoError(t, executor.Execute(t.Context(), work.lease))
	user, found, err := postgres.NewUserReader(fixture.database.admin).Find(t.Context(), original)
	require.NoError(t, err)
	require.True(t, found)
	assert.Equal(t, original, user.IdentityID())

	var dispatched bool

	err = fixture.database.admin.QueryRow(t.Context(),
		"SELECT dispatched_at IS NOT NULL FROM job_attempts WHERE job_id = $1",
		work.lease.Snapshot().JobID.String()).Scan(&dispatched)
	require.NoError(t, err)
	assert.False(t, dispatched, "a verified existing identity needs no new external mutation")
}

func TestIdentityExecutionReconcilesCanceledLocalResult(t *testing.T) {
	t.Parallel()

	fixture := startOryFixture(t)
	work := fixture.provisionWork(t)
	blocker := identityWorkConnection(t)
	transaction, err := blocker.Begin(t.Context())
	require.NoError(t, err)
	t.Cleanup(func() {
		ctx, cancel := cleanupContext(t)
		defer cancel()

		rollbackErr := transaction.Rollback(ctx)
		if rollbackErr != nil {
			assert.ErrorIs(t, rollbackErr, pgx.ErrTxClosed)
		}
	})

	_, err = transaction.Exec(t.Context(), "LOCK TABLE public.cms_users IN ACCESS EXCLUSIVE MODE")
	require.NoError(t, err)

	executor := identityExecutor(t, work.connection, fixture.adminURL)

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	completed := make(chan error, 1)
	go func() { completed <- executor.Execute(ctx, work.lease) }()

	pid := work.connection.PgConn().PID()

	require.Eventually(t, func() bool { return blockedIdentityResult(t, fixture.database.admin, pid) },
		fixtureCleanupTimeout, fixturePollInterval, "result SQL never reached the actual mapping lock")
	cancel()

	select {
	case executionErr := <-completed:
		require.ErrorIs(t, executionErr, context.Canceled)
	case <-time.After(fixtureCleanupTimeout):
		t.Fatal("executor did not release cancellation")
	}

	require.Eventually(t, func() bool { return !blockedIdentityResult(t, fixture.database.admin, pid) },
		fixtureCleanupTimeout, fixturePollInterval, "SQL remained blocked before lock release")
	require.NoError(t, transaction.Rollback(t.Context()))

	assertIdentityReconciles(t, fixture, work)
}

func assertIdentityReconciles(t *testing.T, fixture *oryFixture, work nativeIdentityWork) {
	t.Helper()

	directory, err := admin.NewDirectory(fixture.adminURL, time.Second)
	require.NoError(t, err)
	t.Cleanup(directory.CloseIdleConnections)
	original, found, err := directory.Find(t.Context(), work.input.CommandID, work.input.Email)
	require.NoError(t, err)
	require.True(t, found, "provider effect must precede the canceled SQL result")

	_, found, err = postgres.NewUserReader(fixture.database.admin).Find(t.Context(), original)
	require.NoError(t, err)
	require.False(t, found, "canceled result must roll back the local mapping")

	var state int16

	err = fixture.database.admin.QueryRow(t.Context(),
		"SELECT job_state FROM jobs WHERE id = $1", work.lease.Snapshot().JobID.String()).Scan(&state)
	require.NoError(t, err)
	require.EqualValues(t, jobs.Running, state)

	// Cancellation may close pgx; reconnect without acquiring another claim or changing its token.
	retry := identityExecutor(t, identityWorkConnection(t), fixture.adminURL)
	require.NoError(t, retry.Execute(t.Context(), work.lease))
	user, found, err := postgres.NewUserReader(fixture.database.admin).Find(t.Context(), original)
	require.NoError(t, err)
	require.True(t, found)
	assert.Equal(t, original, user.IdentityID())
	assert.Equal(t, work.input.Email, user.Email())
}

func blockedIdentityResult(t *testing.T, observer *pgx.Conn, pid uint32) bool {
	t.Helper()

	var blocked bool

	err := observer.QueryRow(t.Context(),
		"SELECT EXISTS (SELECT 1 FROM pg_stat_activity WHERE pid = $1 AND state = 'active' "+
			"AND wait_event_type = 'Lock' AND query LIKE '%apply_provision_identity_result%')", pid).Scan(&blocked)
	require.NoError(t, err)

	return blocked
}

func TestIdentityExecutionDeactivatesNativeSession(t *testing.T) {
	t.Parallel()

	fixture := startOryFixture(t)
	account := fixture.createPasswordIdentity(t)
	authenticated := fixture.loginNative(t, account)
	fixture.createLocalMapping(t, account)
	_, err := fixture.database.admin.Exec(t.Context(),
		"UPDATE cms_users SET active = false WHERE ory_identity_id = $1", account.id)
	require.NoError(t, err)

	work := fixture.deactivateWork(t, account)
	executor := identityExecutor(t, work.connection, fixture.adminURL)
	require.NoError(t, executor.Execute(t.Context(), work.lease))

	verifier, err := session.NewVerifier(fixture.publicURL, time.Second)
	require.NoError(t, err)
	t.Cleanup(verifier.CloseIdleConnections)

	credential, err := application.NewBearerCredential(authenticated.token)
	require.NoError(t, err)
	_, err = verifier.Verify(t.Context(), credential)
	require.ErrorIs(t, err, application.ErrUnauthenticated)
	remoteID, err := identifier.Parse(account.id)
	require.NoError(t, err)
	user, found, err := postgres.NewUserReader(fixture.database.admin).Find(t.Context(), remoteID)
	require.NoError(t, err)
	require.True(t, found)
	assert.False(t, user.Active(), "remote deactivation must not reactivate local authority")

	var state, outcome int16

	err = fixture.database.admin.QueryRow(t.Context(),
		"SELECT job.job_state, attempt.outcome FROM jobs job JOIN job_attempts attempt "+
			"ON attempt.job_id = job.id AND attempt.attempt_number = job.attempt_count WHERE job.id = $1",
		work.lease.Snapshot().JobID.String()).Scan(&state, &outcome)
	require.NoError(t, err)
	assert.EqualValues(t, jobs.Succeeded, state)
	assert.EqualValues(t, jobs.Succeeded, outcome)
	fixture.assertSessionLogsRedacted(t, account, authenticated)
}

func (fixture *oryFixture) deactivateWork(t *testing.T, account fixtureAccount) nativeIdentityWork {
	t.Helper()

	var jobID string

	err := fixture.database.admin.QueryRow(t.Context(), "SELECT uuidv7()::text").Scan(&jobID)
	require.NoError(t, err)
	// Existing mapping fixture owns its cleanup.
	cleanupNativeIdentityWork(t, jobID, "")
	_, err = fixture.database.admin.Exec(t.Context(),
		"INSERT INTO jobs (id, job_kind, semantic_key, payload) VALUES ($1, 10, $2, "+
			"jsonb_build_object('identityId', $2::text))", jobID, account.id)
	require.NoError(t, err)

	connection := identityWorkConnection(t)
	duration, err := jobs.NewLeaseDuration(30 * time.Second)
	require.NoError(t, err)
	lease, found, err := postgres.NewJobClaimer(connection).Claim(t.Context(), jobs.DeactivateIdentity, duration)
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, jobID, lease.Snapshot().JobID.String())

	var work nativeIdentityWork

	work.connection, work.lease = connection, lease

	return work
}

func TestIdentityExecutionExpiredClaimCannotCreate(t *testing.T) {
	t.Parallel()

	fixture := startOryFixture(t)
	work := fixture.provisionWorkFor(t, 100*time.Millisecond)
	require.Eventually(t, func() bool {
		var expired bool

		err := fixture.database.admin.QueryRow(t.Context(),
			"SELECT clock_timestamp() >= lease_expires_at FROM jobs WHERE id = $1",
			work.lease.Snapshot().JobID.String()).Scan(&expired)
		require.NoError(t, err)

		return expired
	}, fixtureCleanupTimeout, fixturePollInterval)

	executor := identityExecutor(t, work.connection, fixture.adminURL)
	require.ErrorIs(t, executor.Execute(t.Context(), work.lease), application.ErrJobOwnershipLost)

	directory, err := admin.NewDirectory(fixture.adminURL, time.Second)
	require.NoError(t, err)
	t.Cleanup(directory.CloseIdleConnections)
	_, found, err := directory.Find(t.Context(), work.input.CommandID, work.input.Email)
	require.NoError(t, err)
	assert.False(t, found, "expired claim must never create a native identity")

	var marked bool

	err = fixture.database.admin.QueryRow(t.Context(),
		"SELECT dispatched_at IS NOT NULL FROM job_attempts WHERE job_id = $1",
		work.lease.Snapshot().JobID.String()).Scan(&marked)
	require.NoError(t, err)
	assert.False(t, marked)
}
