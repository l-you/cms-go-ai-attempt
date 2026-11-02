package application_test

import (
	"context"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/jobs"
)

func TestIdentityPollerBoundsStorageOperations(t *testing.T) {
	t.Parallel()

	for _, phase := range []application.JobPollPhase{application.PollQuarantine, application.PollClaim} {
		t.Run(map[application.JobPollPhase]string{
			application.PollQuarantine: "reconcile", application.PollClaim: "claim",
		}[phase], func(t *testing.T) {
			t.Parallel()

			synctest.Test(t, func(t *testing.T) {
				var fixture identityPollFixture

				ctx, cancel := context.WithCancel(t.Context())
				defer cancel()

				if phase == application.PollQuarantine {
					fixture.reconcile = func(ctx context.Context, _ jobs.Kind) (bool, error) {
						<-ctx.Done()

						return false, ctx.Err()
					}
				} else {
					fixture.claim = func(ctx context.Context, _ jobs.Kind) (jobs.Lease, bool, error) {
						<-ctx.Done()

						return jobs.Lease{}, false, ctx.Err()
					}
				}

				poller := fixture.poller(t)

				done := make(chan error, 1)

				go func() { done <- poller.Run(ctx) }()

				synctest.Wait()
				assert.Empty(t, fixture.snapshot().failures)
				time.Sleep(20 * time.Millisecond)
				synctest.Wait()
				require.Len(t, fixture.snapshot().failures, 1)
				assert.Equal(t, phase, fixture.snapshot().failures[0].phase)
				require.ErrorIs(t, fixture.snapshot().failures[0].cause, context.DeadlineExceeded)
				cancel()
				require.ErrorIs(t, <-done, context.Canceled)
			})
		})
	}
}

func TestIdentityPollerCancelsAndJoinsOneActiveClaim(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		var fixture identityPollFixture

		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()

		fixture.claim = func(_ context.Context, kind jobs.Kind) (jobs.Lease, bool, error) {
			return pollFixtureLease(t, kind, 1), true, nil
		}

		var joined atomic.Bool

		fixture.execute = func(ctx context.Context, _ jobs.Lease) error {
			<-ctx.Done()
			time.Sleep(5 * time.Millisecond)
			joined.Store(true)

			return ctx.Err()
		}

		poller := fixture.poller(t)

		done := make(chan error, 1)

		go func() { done <- poller.Run(ctx) }()

		synctest.Wait()
		time.Sleep(100 * time.Millisecond)
		synctest.Wait()
		assert.False(t, joined.Load())
		assert.Empty(t, fixture.snapshot().failures)
		time.Sleep(5 * time.Millisecond)
		synctest.Wait()
		assert.True(t, joined.Load())
		require.Len(t, fixture.snapshot().failures, 1)
		require.ErrorIs(t, fixture.snapshot().failures[0].cause, context.DeadlineExceeded)
		require.Len(t, fixture.snapshot().claims, 1)
		cancel()
		require.ErrorIs(t, <-done, context.Canceled)
	})
}

func TestIdentityPollerParentCancellationJoinsBeforeReturning(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		var fixture identityPollFixture

		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()

		fixture.claim = func(_ context.Context, kind jobs.Kind) (jobs.Lease, bool, error) {
			return pollFixtureLease(t, kind, 1), true, nil
		}

		var joined atomic.Bool

		fixture.execute = func(ctx context.Context, _ jobs.Lease) error {
			<-ctx.Done()
			time.Sleep(5 * time.Millisecond)
			joined.Store(true)

			return ctx.Err()
		}
		poller := fixture.poller(t)

		completed := make(chan error, 1)

		go func() { completed <- poller.Run(ctx) }()

		synctest.Wait()
		cancel()
		synctest.Wait()
		assert.False(t, joined.Load())

		select {
		case err := <-completed:
			t.Fatalf("poller returned before active claim cleanup joined: %v", err)
		default:
		}

		time.Sleep(5 * time.Millisecond)
		require.ErrorIs(t, <-completed, context.Canceled)
		assert.True(t, joined.Load())
		assert.Empty(t, fixture.snapshot().failures)
		assert.Len(t, fixture.snapshot().executions, 1)
	})
}
