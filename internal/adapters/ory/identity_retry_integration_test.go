//go:build integration

package ory_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/ory/admin"
	"github.com/RevoTale/cms-go/internal/adapters/postgres"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/jobs"
)

type nativeRetryCalls struct {
	attempts  atomic.Int32
	forwarded atomic.Int32
}

func TestIdentityRetryWaitsDurablyThenCreatesOneNativeIdentity(t *testing.T) {
	t.Parallel()

	fixture := startOryFixture(t)
	work := fixture.provisionWork(t)
	endpoint, calls := nativeRateLimitedOrigin(t, fixture.adminURL)
	executor := identityExecutor(t, work.connection, endpoint)

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	executionErr := executor.Execute(ctx, work.lease)
	evidence := nativeRetryEvidence(t, executionErr)
	assert.EqualValues(t, 1, calls.attempts.Load())
	assert.Zero(t, calls.forwarded.Load())

	directory, err := admin.NewDirectory(fixture.adminURL, time.Second)
	require.NoError(t, err)
	t.Cleanup(directory.CloseIdleConnections)
	_, found, err := directory.Find(ctx, work.input.CommandID, work.input.Email)
	require.NoError(t, err)
	require.False(t, found, "admission refusal must not create a real provider identity")

	plan, err := application.PlanIdentityRetry(work.lease, evidence)
	require.NoError(t, err)
	applied, err := postgres.NewJobLeaseManager(work.connection).ScheduleRetry(ctx, work.lease, plan)
	require.NoError(t, err)
	require.True(t, applied)

	duration, err := jobs.NewLeaseDuration(30 * time.Second)
	require.NoError(t, err)

	claimer := postgres.NewJobClaimer(work.connection)
	_, found, err = claimer.Claim(ctx, jobs.ProvisionIdentity, duration)
	require.NoError(t, err)
	require.False(t, found, "no claim or provider effect before Retry-After")
	assert.EqualValues(t, 1, calls.attempts.Load())

	waitNativeRetryReady(t, fixture, work)

	next, found, err := claimer.Claim(ctx, jobs.ProvisionIdentity, duration)
	require.NoError(t, err)
	require.True(t, found)
	require.EqualValues(t, 2, next.Snapshot().Attempt)
	assert.NotEqual(t, work.lease.Snapshot().OwnerID, next.Snapshot().OwnerID)
	require.NoError(t, executor.Execute(ctx, next))
	assert.EqualValues(t, 2, calls.attempts.Load())
	assert.EqualValues(t, 1, calls.forwarded.Load())
	assertNativeRetryResult(t, fixture, work, directory)
}

func nativeRateLimitedOrigin(t *testing.T, origin string) (string, *nativeRetryCalls) {
	t.Helper()

	return nativeAdmissionOrigin(t, origin, http.StatusTooManyRequests)
}

func nativeAdmissionOrigin(t *testing.T, origin string, refusal int) (string, *nativeRetryCalls) {
	t.Helper()

	target, err := url.Parse(origin)
	require.NoError(t, err)

	var transport http.Transport

	transport.ResponseHeaderTimeout = time.Second
	t.Cleanup(transport.CloseIdleConnections)

	var calls nativeRetryCalls

	proxy := httputil.NewSingleHostReverseProxy(target)
	proxy.Transport = &transport
	proxy.ErrorHandler = func(writer http.ResponseWriter, _ *http.Request, _ error) {
		writer.WriteHeader(http.StatusBadGateway)
	}
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.Method == http.MethodPost {
			if calls.attempts.Add(1) == 1 {
				writer.Header().Set("Retry-After", "2")
				writer.WriteHeader(refusal)

				return
			}

			calls.forwarded.Add(1)
		}

		proxy.ServeHTTP(writer, request)
	}))
	t.Cleanup(server.Close)

	return server.URL, &calls
}

func waitNativeRetryReady(t *testing.T, fixture *oryFixture, work nativeIdentityWork) {
	t.Helper()

	require.Eventually(t, func() bool {
		var ready bool

		err := fixture.database.admin.QueryRow(t.Context(),
			"SELECT clock_timestamp() >= next_run_at FROM jobs WHERE id = $1",
			work.lease.Snapshot().JobID.String()).Scan(&ready)
		require.NoError(t, err)

		return ready
	}, 3*time.Second, fixturePollInterval)
}

func assertNativeRetryResult(
	t *testing.T, fixture *oryFixture, work nativeIdentityWork, directory *admin.Directory,
) {
	t.Helper()

	remoteID, found, err := directory.Find(t.Context(), work.input.CommandID, work.input.Email)
	require.NoError(t, err)
	require.True(t, found)
	user, found, err := postgres.NewUserReader(fixture.database.admin).Find(t.Context(), remoteID)
	require.NoError(t, err)
	require.True(t, found)
	assert.Equal(t, work.input.Email, user.Email())
	assert.Equal(t, work.input.Role, user.Role())
	assert.True(t, user.Active())

	var retained bool

	err = fixture.database.admin.QueryRow(t.Context(),
		"SELECT job.job_state = 3 AND job.attempt_count = 2 "+
			"AND first.outcome = 4 AND first.error_class = 4 AND first.dispatched_at IS NOT NULL "+
			"AND first.retry_delay_ms = 2000 AND first.retry_minimum_ms = 2000 "+
			"AND first.retry_at = first.finished_at + interval '2 seconds' "+
			"AND second.outcome = 3 AND second.error_class IS NULL AND second.dispatched_at IS NOT NULL "+
			"AND second.started_at >= first.retry_at AND second.lease_owner <> first.lease_owner "+
			"AND job.finished_at = second.finished_at AND job.lease_owner IS NULL "+
			"FROM jobs job JOIN job_attempts first ON first.job_id = job.id AND first.attempt_number = 1 "+
			"JOIN job_attempts second ON second.job_id = job.id AND second.attempt_number = 2 WHERE job.id = $1",
		work.lease.Snapshot().JobID.String()).Scan(&retained)
	require.NoError(t, err)
	assert.True(t, retained, "both actual attempts must retain exact committed provider/result facts")
}

func nativeRetryEvidence(t *testing.T, executionErr error) application.IdentityFailureEvidence {
	t.Helper()

	var failure application.IdentityFailureError

	require.ErrorAs(t, executionErr, &failure)
	evidence, valid := failure.Evidence()
	require.True(t, valid)
	require.Equal(t, application.IdentityRetryable, evidence.Kind)
	require.Equal(t, 2*time.Second, evidence.RetryAfter)
	require.True(t, evidence.RetryAllowed)

	return evidence
}
