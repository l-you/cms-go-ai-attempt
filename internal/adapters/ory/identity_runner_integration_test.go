//go:build integration

package ory_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/ory/admin"
	"github.com/RevoTale/cms-go/internal/adapters/postgres"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/jobs"
)

func TestLeaseRunnerNativeOryCompletesPastOriginalGrant(t *testing.T) {
	t.Parallel()

	fixture := startOryFixture(t)
	work := fixture.provisionWorkFor(t, 900*time.Millisecond)
	upstream := delayedIdentityOrigin(t, fixture.adminURL)
	pool, err := postgres.OpenWorker(t.Context(), os.Getenv("CMS_TEST_DATABASE_URL"), 2)
	require.NoError(t, err)
	t.Cleanup(pool.Close)
	worker, err := pool.Acquire(t.Context())
	require.NoError(t, err)
	t.Cleanup(worker.Release)
	heartbeat, err := pool.Acquire(t.Context())
	require.NoError(t, err)
	t.Cleanup(heartbeat.Release)
	executor := identityExecutor(t, worker.Conn(), upstream)
	grant, err := jobs.NewLeaseDuration(900 * time.Millisecond)
	require.NoError(t, err)
	runner, err := application.NewLeaseRunner(executor, postgres.NewJobLeaseManager(heartbeat.Conn()), grant)
	require.NoError(t, err)

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	require.NoError(t, runner.Run(ctx, work.lease))
	assertNativeLeaseResult(t, fixture, work)
}

func assertNativeLeaseResult(t *testing.T, fixture *oryFixture, work nativeIdentityWork) {
	t.Helper()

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

	var state int16

	var attempts int32

	var finished, expiry time.Time

	err = fixture.database.admin.QueryRow(t.Context(),
		"SELECT job.job_state, job.attempt_count, job.finished_at, attempt.lease_expires_at FROM jobs job "+
			"JOIN job_attempts attempt ON attempt.job_id = job.id AND attempt.attempt_number = job.attempt_count "+
			"WHERE job.id = $1", work.lease.Snapshot().JobID.String()).Scan(&state, &attempts, &finished, &expiry)
	require.NoError(t, err)
	assert.EqualValues(t, jobs.Succeeded, state)
	assert.EqualValues(t, 1, attempts)
	assert.True(t, finished.After(work.lease.Snapshot().ExpiresAt))
	assert.True(t, expiry.After(finished))
	assert.False(t, fixture.logs.contains(work.input.Email.String()))
}

func delayedIdentityOrigin(t *testing.T, origin string) string {
	t.Helper()

	target, err := url.Parse(origin)
	require.NoError(t, err)

	var transport http.Transport

	transport.ResponseHeaderTimeout = time.Second
	t.Cleanup(transport.CloseIdleConnections)

	proxy := httputil.NewSingleHostReverseProxy(target)
	proxy.Transport = &transport
	proxy.ErrorHandler = func(writer http.ResponseWriter, _ *http.Request, _ error) {
		writer.WriteHeader(http.StatusBadGateway)
	}
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		delay := time.NewTimer(600 * time.Millisecond)
		defer delay.Stop()

		select {
		case <-delay.C:
			proxy.ServeHTTP(writer, request)
		case <-request.Context().Done():
			return
		}
	}))
	t.Cleanup(server.Close)

	return server.URL
}
