//go:build integration

package postgres_test

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/jobs"
	"github.com/RevoTale/cms-go/internal/load"
)

type sqlLeaseExecutor struct {
	connection *pgx.Conn
	pause      time.Duration
}

type sqlLeaseFixture struct {
	runner   *application.LeaseRunner
	lease    jobs.Lease
	observer *pgx.Conn
	executor *pgx.Conn
}

func (executor sqlLeaseExecutor) Execute(ctx context.Context, lease jobs.Lease) error {
	_, err := executor.connection.Exec(ctx, "SELECT pg_sleep($1)", executor.pause.Seconds())
	if err != nil {
		return fmt.Errorf("SQL work fixture: %w", err)
	}

	completed, err := postgres.NewJobLeaseManager(executor.connection).Succeed(ctx, lease)
	if err != nil {
		return fmt.Errorf("SQL completion fixture: %w", err)
	}

	if !completed {
		return application.ErrJobOwnershipLost
	}

	return nil
}

func newSQLLeaseFixture(t *testing.T, pause time.Duration) sqlLeaseFixture {
	t.Helper()

	observer, _ := committedIdentityJob(t)
	grant, err := jobs.NewLeaseDuration(600 * time.Millisecond)
	require.NoError(t, err)
	lease, found, err := postgres.NewJobClaimer(observer).Claim(t.Context(), jobs.ProvisionIdentity, grant)
	require.NoError(t, err)
	require.True(t, found)
	pool, err := postgres.OpenWorker(t.Context(), os.Getenv("CMS_TEST_DATABASE_URL"), 2)
	require.NoError(t, err)
	t.Cleanup(pool.Close)
	workerConnection, err := pool.Acquire(t.Context())
	require.NoError(t, err)
	t.Cleanup(workerConnection.Release)
	heartbeatConnection, err := pool.Acquire(t.Context())
	require.NoError(t, err)
	t.Cleanup(heartbeatConnection.Release)

	worker := workerConnection.Conn()
	runner, err := application.NewLeaseRunner(sqlLeaseExecutor{connection: worker, pause: pause},
		postgres.NewJobLeaseManager(heartbeatConnection.Conn()), grant)
	require.NoError(t, err)

	return sqlLeaseFixture{runner: runner, lease: lease, observer: observer, executor: worker}
}

func TestLeaseRunnerNativeSQLKeepsOriginalClaimAlive(t *testing.T) {
	t.Parallel()

	fixture := newSQLLeaseFixture(t, 1400*time.Millisecond)

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	completed := make(chan error, 1)
	go func() { completed <- fixture.runner.Run(ctx, fixture.lease) }()

	waitJobLeaseExpiry(t, fixture.observer, fixture.lease)

	grant, err := jobs.NewLeaseDuration(time.Second)
	require.NoError(t, err)
	_, found, err := postgres.NewJobClaimer(fixture.observer).Claim(t.Context(), jobs.ProvisionIdentity, grant)
	require.NoError(t, err)
	assert.False(t, found, "a maintained running claim must not be reclaimed")
	require.NoError(t, <-completed)

	var state int16

	var finished, expiry time.Time

	err = fixture.observer.QueryRow(t.Context(),
		"SELECT job.job_state, job.finished_at, attempt.lease_expires_at FROM jobs job "+
			"JOIN job_attempts attempt ON attempt.job_id = job.id AND attempt.attempt_number = job.attempt_count "+
			"WHERE job.id = $1", fixture.lease.Snapshot().JobID.String()).Scan(&state, &finished, &expiry)
	require.NoError(t, err)
	assert.EqualValues(t, jobs.Succeeded, state)
	assert.True(t, finished.After(fixture.lease.Snapshot().ExpiresAt))
	assert.True(t, expiry.After(fixture.lease.Snapshot().ExpiresAt))
	assert.True(t, finished.Before(expiry))
}

func TestLeaseRunnerNativeSQLCancellationJoinsActualBackend(t *testing.T) {
	t.Parallel()

	fixture := newSQLLeaseFixture(t, 10*time.Second)

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	completed := make(chan error, 1)
	go func() { completed <- fixture.runner.Run(ctx, fixture.lease) }()

	pid := int64(fixture.executor.PgConn().PID())

	require.Eventually(t, func() bool { return sqlLeaseWorkActive(t, fixture.observer, pid) },
		time.Second, 5*time.Millisecond, "actual SQL sleep never started")
	cancel()
	require.ErrorIs(t, <-completed, context.Canceled)
	assert.False(t, sqlLeaseWorkActive(t, fixture.observer, pid), "Run returned before actual SQL stopped")

	var unfinished bool

	err := fixture.observer.QueryRow(t.Context(),
		"SELECT job.job_state = 2 AND job.finished_at IS NULL AND attempt.outcome IS NULL "+
			"FROM jobs job JOIN job_attempts attempt ON attempt.job_id = job.id "+
			"AND attempt.attempt_number = job.attempt_count WHERE job.id = $1",
		fixture.lease.Snapshot().JobID.String()).Scan(&unfinished)
	require.NoError(t, err)
	assert.True(t, unfinished, "canceled work must never fabricate a terminal success")
}

func sqlLeaseWorkActive(t *testing.T, observer *pgx.Conn, pid int64) bool {
	t.Helper()

	var active bool

	err := observer.QueryRow(t.Context(),
		"SELECT EXISTS (SELECT 1 FROM pg_stat_activity WHERE pid::bigint = $1 "+
			"AND state = 'active' AND wait_event = 'PgSleep' AND query LIKE '%pg_sleep%')", pid).Scan(&active)
	require.NoError(t, err)

	return active
}

func TestWorkerPoolOverridesURLHintsAndBoundsStatements(t *testing.T) {
	t.Parallel()

	databaseURL := os.Getenv("CMS_TEST_DATABASE_URL")
	require.NoError(t, load.ValidateLocalDatabase(databaseURL))

	address, err := url.Parse(databaseURL)
	require.NoError(t, err)

	hints := address.Query()
	hints.Set("pool_max_conns", "99")
	hints.Set("pool_min_conns", "99")
	hints.Set("pool_min_idle_conns", "99")
	hints.Set("statement_timeout", "0")
	address.RawQuery = hints.Encode()
	pool, err := postgres.OpenWorker(t.Context(), address.String(), 2)
	require.NoError(t, err)
	t.Cleanup(pool.Close)
	configuration := pool.Config()
	assert.EqualValues(t, 2, configuration.MaxConns)
	assert.Zero(t, configuration.MinConns)
	assert.Zero(t, configuration.MinIdleConns)

	var timeout, name, zone string

	err = pool.QueryRow(t.Context(),
		"SELECT current_setting('statement_timeout'), current_setting('application_name'), current_setting('TimeZone')").
		Scan(&timeout, &name, &zone)
	require.NoError(t, err)
	assert.Equal(t, "5s", timeout)
	assert.Equal(t, "cms-worker", name)
	assert.Equal(t, "UTC", zone)
}

func TestWorkerPoolRejectsInvalidCapacity(t *testing.T) {
	t.Parallel()

	for _, maximum := range []int32{-1, 0, 1, 21} {
		pool, err := postgres.OpenWorker(t.Context(), os.Getenv("CMS_TEST_DATABASE_URL"), maximum)
		require.Error(t, err)
		assert.Nil(t, pool)
	}
}
