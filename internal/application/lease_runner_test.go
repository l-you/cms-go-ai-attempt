package application_test

import (
	"context"
	"errors"
	"fmt"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/jobs"
)

var errPrivateLeaseRunner = errors.New("private provider details")

func TestLeaseRunnerMaintainsWorkPastOriginalExpiry(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		fixture := newLeaseRunnerFixture(t)
		fixture.work = func(ctx context.Context) error {
			select {
			case <-time.After(260 * time.Millisecond):
				return nil
			case <-ctx.Done():
				return fmt.Errorf("work interrupted: %w", ctx.Err())
			}
		}

		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		defer cancel()

		require.NoError(t, fixture.runner(t).Run(ctx, fixture.lease))
		assert.GreaterOrEqual(t, fixture.calls.Load(), int32(3))
		assert.EqualValues(t, 1, fixture.executions.Load())
	})
}

func TestLeaseRunnerLostHeartbeatCancelsAndJoins(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		fixture := newLeaseRunnerFixture(t)
		fixture.heartbeat = func(_ context.Context, lease jobs.Lease) (jobs.Lease, bool, error) {
			return lease, fixture.calls.Load() == 1, nil
		}

		var finished atomic.Bool

		fixture.work = func(ctx context.Context) error {
			<-ctx.Done()
			time.Sleep(20 * time.Millisecond)
			finished.Store(true)

			return fmt.Errorf("work canceled: %w", ctx.Err())
		}

		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		defer cancel()

		err := fixture.runner(t).Run(ctx, fixture.lease)
		require.ErrorIs(t, err, application.ErrJobOwnershipLost)
		assert.True(t, finished.Load(), "Run must join canceled work before returning")
	})
}

func TestLeaseRunnerBoundsHeartbeatAndRedactsFailure(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		fixture := newLeaseRunnerFixture(t)
		fixture.heartbeat = func(ctx context.Context, lease jobs.Lease) (jobs.Lease, bool, error) {
			if fixture.calls.Load() == 1 {
				return lease, true, nil
			}

			<-ctx.Done()

			return jobs.Lease{}, false, fmt.Errorf("%w: %w", errPrivateLeaseRunner, ctx.Err())
		}
		fixture.work = func(ctx context.Context) error {
			<-ctx.Done()

			return fmt.Errorf("work canceled: %w", ctx.Err())
		}

		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		defer cancel()

		err := fixture.runner(t).Run(ctx, fixture.lease)
		require.ErrorIs(t, err, context.DeadlineExceeded)
		require.ErrorIs(t, err, application.ErrJobRunUnavailable)
		assert.NotContains(t, fmt.Sprintf("%v / %#v", err, err), errPrivateLeaseRunner.Error())
	})
}

func TestLeaseRunnerRequiresDeadlineAndValidLease(t *testing.T) {
	t.Parallel()

	fixture := newLeaseRunnerFixture(t)
	runner := fixture.runner(t)
	require.Error(t, runner.Run(context.WithoutCancel(t.Context()), fixture.lease))

	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()

	require.Error(t, runner.Run(ctx, jobs.Lease{}))
	cancel()
	require.ErrorIs(t, runner.Run(ctx, fixture.lease), context.Canceled)
	assert.Zero(t, fixture.executions.Load())
	assert.Zero(t, fixture.calls.Load())
}

func TestLeaseRunnerExpiryCancelsWorkDuringHeartbeatCleanup(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		fixture := newLeaseRunnerFixture(t)
		fixture.heartbeat = func(ctx context.Context, lease jobs.Lease) (jobs.Lease, bool, error) {
			if fixture.calls.Load() == 1 {
				return lease, true, nil
			}

			<-ctx.Done()
			time.Sleep(100 * time.Millisecond)

			return jobs.Lease{}, false, fmt.Errorf("heartbeat cleanup: %w", ctx.Err())
		}
		canceledAt := make(chan time.Time, 1)
		fixture.work = func(ctx context.Context) error {
			<-ctx.Done()

			canceledAt <- time.Now()

			return fmt.Errorf("work canceled: %w", ctx.Err())
		}

		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		defer cancel()

		require.ErrorIs(t, fixture.runner(t).Run(ctx, fixture.lease), application.ErrJobOwnershipLost)
		assert.False(t, (<-canceledAt).After(fixture.lease.Snapshot().ExpiresAt),
			"expiry must cancel execution even while heartbeat transport cleanup is still running")
	})
}

func TestLeaseRunnerRetainsConcurrentParentCancellationCause(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		const resultRaceRuns = 64

		for range resultRaceRuns {
			fixture := newLeaseRunnerFixture(t)
			bounded, stop := context.WithTimeout(t.Context(), time.Second)
			parent, cancelCause := context.WithCancelCause(bounded)
			fixture.work = func(ctx context.Context) error {
				cancelCause(errPrivateLeaseRunner)

				return fmt.Errorf("work canceled: %w", ctx.Err())
			}

			err := fixture.runner(t).Run(parent, fixture.lease)

			stop()
			require.ErrorIs(t, err, errPrivateLeaseRunner, "completion selection must retain the stop cause")
		}
	})
}

func TestLeaseRunnerPreCanceledParentRetainsCause(t *testing.T) {
	t.Parallel()

	fixture := newLeaseRunnerFixture(t)

	bounded, stop := context.WithTimeout(t.Context(), time.Second)
	defer stop()

	parent, cancelCause := context.WithCancelCause(bounded)
	cancelCause(errPrivateLeaseRunner)

	err := fixture.runner(t).Run(parent, fixture.lease)
	require.ErrorIs(t, err, context.Canceled)
	require.ErrorIs(t, err, errPrivateLeaseRunner)
	assert.Zero(t, fixture.executions.Load())
}

func TestLeaseRunnerRejectsChangedRenewalFacts(t *testing.T) {
	t.Parallel()

	for _, alter := range []func(*jobs.LeaseSnapshot){
		func(snapshot *jobs.LeaseSnapshot) { snapshot.Attempt++ },
		func(snapshot *jobs.LeaseSnapshot) { snapshot.Kind = jobs.DeactivateIdentity },
		func(snapshot *jobs.LeaseSnapshot) { snapshot.ExpiresAt = snapshot.ExpiresAt.Add(-time.Millisecond) },
	} {
		fixture := newLeaseRunnerFixture(t)
		snapshot := fixture.lease.Snapshot()
		alter(&snapshot)
		changed, err := jobs.NewLease(snapshot)
		require.NoError(t, err)

		fixture.heartbeat = func(_ context.Context, _ jobs.Lease) (jobs.Lease, bool, error) {
			return changed, true, nil
		}
		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		err = fixture.runner(t).Run(ctx, fixture.lease)

		cancel()
		require.ErrorIs(t, err, application.ErrJobOwnershipLost)
		assert.Zero(t, fixture.executions.Load())
	}
}

func TestLeaseRunnerRejectsConcurrentUse(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		fixture := newLeaseRunnerFixture(t)
		started, release := make(chan struct{}), make(chan struct{})
		fixture.work = func(ctx context.Context) error {
			close(started)

			select {
			case <-release:
				return nil
			case <-ctx.Done():
				return fmt.Errorf("work canceled: %w", ctx.Err())
			}
		}

		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		defer cancel()

		runner := fixture.runner(t)
		completed := make(chan error, 1)

		go func() { completed <- runner.Run(ctx, fixture.lease) }()

		<-started
		require.Error(t, runner.Run(ctx, fixture.lease))
		close(release)
		require.NoError(t, <-completed)
		assert.EqualValues(t, 1, fixture.executions.Load())
	})
}

func TestLeaseRunnerRejectsInvalidConfiguration(t *testing.T) {
	t.Parallel()

	fixture := newLeaseRunnerFixture(t)
	_, err := application.NewLeaseRunner(nil, fixture, fixture.grant)
	require.Error(t, err)
	_, err = application.NewLeaseRunner(fixture, nil, fixture.grant)
	require.Error(t, err)
	_, err = application.NewLeaseRunner(fixture, fixture, jobs.LeaseDuration{})
	require.Error(t, err)
	short, err := jobs.NewLeaseDuration(2 * time.Millisecond)
	require.NoError(t, err)
	_, err = application.NewLeaseRunner(fixture, fixture, short)
	require.Error(t, err)

	var absent *application.LeaseRunner

	require.Error(t, absent.Run(t.Context(), fixture.lease))
}
