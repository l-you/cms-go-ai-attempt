package application_test

import (
	"context"
	"fmt"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/jobs"
)

func TestIdentityPollerAlternatesKindsWithoutReexecutingClaims(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()

		var (
			fixture identityPollFixture
			ordinal int32
		)

		fixture.claim = func(_ context.Context, kind jobs.Kind) (jobs.Lease, bool, error) {
			ordinal++

			return pollFixtureLease(t, kind, ordinal), true, nil
		}
		fixture.execute = func(_ context.Context, _ jobs.Lease) error {
			if len(fixture.snapshot().executions) == 4 {
				cancel()
			}

			return nil
		}
		err := fixture.poller(t).Run(ctx)
		require.ErrorIs(t, err, context.Canceled)

		expected := []jobs.Kind{
			jobs.ProvisionIdentity, jobs.DeactivateIdentity, jobs.ProvisionIdentity, jobs.DeactivateIdentity,
		}
		assert.Equal(t, expected, fixture.snapshot().claims)
		assert.Equal(t, expected, fixture.snapshot().reconciled)
		require.Len(t, fixture.snapshot().executions, 4)

		for index, lease := range fixture.snapshot().executions {
			assert.Equal(t, expected[index], lease.Snapshot().Kind)
			assert.EqualValues(t, index+1, lease.Snapshot().Attempt)
		}

		assert.Empty(t, fixture.snapshot().failures)
	})
}

func TestIdentityPollerIdleWaitIsCancellableAndDoesNotSpin(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		var fixture identityPollFixture

		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()

		poller := fixture.poller(t)

		done := make(chan error, 1)

		go func() { done <- poller.Run(ctx) }()

		synctest.Wait()
		require.Len(t, fixture.snapshot().claims, 1)
		time.Sleep(9 * time.Millisecond)
		synctest.Wait()
		require.Len(t, fixture.snapshot().claims, 1)
		time.Sleep(time.Millisecond)
		synctest.Wait()
		assert.Equal(t, []jobs.Kind{jobs.ProvisionIdentity, jobs.DeactivateIdentity}, fixture.snapshot().claims)
		cancel()
		require.ErrorIs(t, <-done, context.Canceled)
		assert.Empty(t, fixture.snapshot().executions)
		assert.Empty(t, fixture.snapshot().failures)
	})
}

func TestIdentityPollerReportsAndBacksOffWithoutSameClaimRetry(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		var fixture identityPollFixture

		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()

		fixture.claim = func(_ context.Context, kind jobs.Kind) (jobs.Lease, bool, error) {
			return pollFixtureLease(t, kind, 1), true, nil
		}
		fixture.execute = func(_ context.Context, _ jobs.Lease) error { return errPollerPrivate }

		poller := fixture.poller(t)

		done := make(chan error, 1)

		go func() { done <- poller.Run(ctx) }()

		synctest.Wait()
		require.Len(t, fixture.snapshot().executions, 1)
		require.Len(t, fixture.snapshot().failures, 1)
		assert.Equal(t, application.PollExecution, fixture.snapshot().failures[0].phase)
		require.ErrorIs(t, fixture.snapshot().failures[0].cause, errPollerPrivate)
		reported := fixture.snapshot().failures[0].cause
		assert.NotContains(t, fmt.Sprintf("%v / %#v", reported, reported), "private")
		time.Sleep(39 * time.Millisecond)
		synctest.Wait()
		require.Len(t, fixture.snapshot().executions, 1)
		time.Sleep(time.Millisecond)
		synctest.Wait()
		require.Len(t, fixture.snapshot().executions, 2)
		assert.Equal(t, jobs.DeactivateIdentity, fixture.snapshot().executions[1].Snapshot().Kind)
		cancel()
		require.ErrorIs(t, <-done, context.Canceled)
	})
}
