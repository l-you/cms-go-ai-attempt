package application_test

import (
	"context"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/jobs"
)

func TestIdentityPollerRequiresCompleteBoundedConfiguration(t *testing.T) {
	t.Parallel()

	var fixture identityPollFixture
	for _, change := range []func(*application.IdentityPollerOptions){
		func(o *application.IdentityPollerOptions) { o.Claimer = nil },
		func(o *application.IdentityPollerOptions) { o.Expiry = nil },
		func(o *application.IdentityPollerOptions) { o.Runner = nil },
		func(o *application.IdentityPollerOptions) { o.Reporter = nil },
		func(o *application.IdentityPollerOptions) { o.Grant = jobs.LeaseDuration{} },
		func(o *application.IdentityPollerOptions) { o.IdleWait = 0 },
		func(o *application.IdentityPollerOptions) { o.ErrorWait = time.Millisecond },
		func(o *application.IdentityPollerOptions) { o.IdleWait = time.Nanosecond },
		func(o *application.IdentityPollerOptions) { o.ErrorWait = 2 * time.Minute },
		func(o *application.IdentityPollerOptions) { o.StorageTimeout = 0 },
		func(o *application.IdentityPollerOptions) { o.StorageTimeout = 6 * time.Second },
		func(o *application.IdentityPollerOptions) { o.ClaimTimeout = 0 },
		func(o *application.IdentityPollerOptions) { o.ClaimTimeout = 3 * time.Minute },
	} {
		options := fixture.options(t)
		change(&options)
		poller, err := application.NewIdentityPoller(options)
		require.Error(t, err)
		assert.Nil(t, poller)
	}

	var missing *application.IdentityPoller

	require.Error(t, missing.Run(t.Context()))
}

func TestIdentityPollerRejectsReturnedMalformedClaims(t *testing.T) {
	t.Parallel()

	for _, lease := range []jobs.Lease{{}, pollFixtureLease(t, jobs.Translate, 1)} {
		var fixture identityPollFixture

		ctx, cancel := context.WithCancel(t.Context())
		fixture.claim = func(_ context.Context, _ jobs.Kind) (jobs.Lease, bool, error) {
			return lease, true, nil
		}
		fixture.report = cancel
		err := fixture.poller(t).Run(ctx)

		cancel()
		require.ErrorIs(t, err, context.Canceled)
		require.Len(t, fixture.snapshot().failures, 1)
		assert.Equal(t, application.PollClaim, fixture.snapshot().failures[0].phase)
		assert.Empty(t, fixture.snapshot().executions)
	}
}

func TestIdentityPollerSerializesRunAndCanRestartAfterJoin(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		var fixture identityPollFixture

		poller := fixture.poller(t)

		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()

		done := make(chan error, 1)
		go func() { done <- poller.Run(ctx) }()

		synctest.Wait()
		require.Error(t, poller.Run(ctx))
		require.Len(t, fixture.snapshot().claims, 1)
		cancel()
		require.ErrorIs(t, <-done, context.Canceled)

		next, stop := context.WithCancel(t.Context())
		defer stop()

		fixture.claim = func(_ context.Context, _ jobs.Kind) (jobs.Lease, bool, error) {
			stop()

			return jobs.Lease{}, false, nil
		}

		require.ErrorIs(t, poller.Run(next), context.Canceled)
		assert.Len(t, fixture.snapshot().claims, 2)
	})
}

func TestIdentityPollerPreservesStopCauseWithoutWork(t *testing.T) {
	t.Parallel()

	var fixture identityPollFixture

	ctx, cancel := context.WithCancelCause(t.Context())
	cancel(errPollerPrivate)

	err := fixture.poller(t).Run(ctx)
	require.ErrorIs(t, err, context.Canceled)
	require.ErrorIs(t, err, errPollerPrivate)
	assert.Empty(t, fixture.snapshot().claims)
	assert.Empty(t, fixture.snapshot().reconciled)
	assert.Empty(t, fixture.snapshot().failures)
}

func TestIdentityPollerAcceptsDocumentedDurationBoundaries(t *testing.T) {
	t.Parallel()

	var fixture identityPollFixture

	options := fixture.options(t)
	grant, err := jobs.NewLeaseDuration(time.Minute)
	require.NoError(t, err)

	options.Grant, options.IdleWait, options.ErrorWait = grant, time.Minute, time.Minute
	options.StorageTimeout, options.ClaimTimeout = 5*time.Second, 2*time.Minute
	_, err = application.NewIdentityPoller(options)
	require.NoError(t, err)

	grant, err = jobs.NewLeaseDuration(time.Millisecond)
	require.NoError(t, err)

	options.Grant = grant
	_, err = application.NewIdentityPoller(options)
	require.Error(t, err)

	grant, err = jobs.NewLeaseDuration(3 * time.Millisecond)
	require.NoError(t, err)

	options.Grant = grant
	_, err = application.NewIdentityPoller(options)
	require.NoError(t, err)
}
