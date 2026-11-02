//go:build integration

package ory_test

import (
	"context"
	"errors"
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

var errNativeAcceptedReplyLost = errors.New("owned native identity reply dropped")

type createReplyLoss struct {
	creates atomic.Int32
	finds   atomic.Int32
	dropped atomic.Int32
}

func TestIdentityExecutionNativeCreateReplyLoss(t *testing.T) {
	t.Parallel()

	for _, resolve := range []bool{true, false} {
		name := "positive lookup"
		if !resolve {
			name = "lookup reply also lost"
		}

		t.Run(name, func(t *testing.T) {
			t.Parallel()

			fixture := startOryFixture(t)
			work := fixture.provisionWork(t)
			endpoint, calls := nativeReplyLossOrigin(t, fixture.adminURL, resolve)
			executor := identityExecutor(t, work.connection, endpoint)

			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()

			err := executor.Execute(ctx, work.lease)
			if resolve {
				require.NoError(t, err)
			} else {
				assertNativeIdentityFailure(t, err, application.IdentityUncertain)

				settled, settleErr := postgres.NewJobLeaseManager(work.connection).FailUnverified(ctx, work.lease)
				require.NoError(t, settleErr)
				require.True(t, settled)
			}

			assert.EqualValues(t, 1, calls.creates.Load(), "an uncertain Create must never be repeated")
			assert.EqualValues(t, 2, calls.finds.Load())

			expectedDrops := int32(1)
			if !resolve {
				expectedDrops++
			}

			assert.Equal(t, expectedDrops, calls.dropped.Load())
			assertNativeReplyLossResult(t, fixture, work, resolve)
		})
	}
}

func nativeReplyLossOrigin(t *testing.T, origin string, resolve bool) (string, *createReplyLoss) {
	t.Helper()

	target, err := url.Parse(origin)
	require.NoError(t, err)

	var transport http.Transport

	transport.ResponseHeaderTimeout = time.Second
	t.Cleanup(transport.CloseIdleConnections)

	var calls createReplyLoss

	proxy := httputil.NewSingleHostReverseProxy(target)
	proxy.Transport = &transport
	proxy.ModifyResponse = func(response *http.Response) error {
		if response.Request == nil {
			return nil
		}

		if response.Request.Method == http.MethodPost && response.StatusCode == http.StatusCreated ||
			!resolve && response.Request.Method == http.MethodGet && response.StatusCode == http.StatusOK {
			calls.dropped.Add(1)

			return errNativeAcceptedReplyLost
		}

		return nil
	}
	proxy.ErrorHandler = func(writer http.ResponseWriter, _ *http.Request, _ error) {
		connection, _, hijackErr := http.NewResponseController(writer).Hijack()
		if assert.NoError(t, hijackErr) {
			assert.NoError(t, connection.Close())
		}
	}
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.Method == http.MethodPost {
			calls.creates.Add(1)
		}

		if request.Method == http.MethodGet {
			calls.finds.Add(1)
		}

		proxy.ServeHTTP(writer, request)
	}))
	t.Cleanup(server.Close)

	return server.URL, &calls
}

func assertNativeReplyLossResult(t *testing.T, fixture *oryFixture, work nativeIdentityWork, resolve bool) {
	t.Helper()

	directory, err := admin.NewDirectory(fixture.adminURL, time.Second)
	require.NoError(t, err)
	t.Cleanup(directory.CloseIdleConnections)
	remoteID, found, err := directory.Find(t.Context(), work.input.CommandID, work.input.Email)
	require.NoError(t, err)
	require.True(t, found, "the actual native Create completed despite its lost reply")
	user, found, err := postgres.NewUserReader(fixture.database.admin).Find(t.Context(), remoteID)
	require.NoError(t, err)
	assert.Equal(t, resolve, found)

	if found {
		assert.Equal(t, work.input.Email, user.Email())
		assert.True(t, user.Active())
	}

	var state, outcome, class int16

	var marked bool

	err = fixture.database.admin.QueryRow(t.Context(),
		"SELECT job.job_state, attempt.outcome, coalesce(job.error_class, 0), attempt.dispatched_at IS NOT NULL "+
			"FROM jobs job JOIN job_attempts attempt ON attempt.job_id = job.id "+
			"AND attempt.attempt_number = job.attempt_count WHERE job.id = $1",
		work.lease.Snapshot().JobID.String()).Scan(&state, &outcome, &class, &marked)
	require.NoError(t, err)

	expectedState, expectedClass := jobs.OutcomeUnknown, jobs.UncertainEffect
	if resolve {
		expectedState, expectedClass = jobs.Succeeded, 0
	}

	assert.EqualValues(t, expectedState, state)
	assert.Equal(t, state, outcome)
	assert.EqualValues(t, expectedClass, class)
	assert.True(t, marked)

	duration, err := jobs.NewLeaseDuration(time.Second)
	require.NoError(t, err)
	_, found, err = postgres.NewJobClaimer(work.connection).Claim(t.Context(), jobs.ProvisionIdentity, duration)
	require.NoError(t, err)
	assert.False(t, found, "terminal success or unknown must never be automatically reclaimed")
}
