package application_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/jobs"
)

func TestIdentityOutcomeDoesNotWriteAfterCancellationOrOwnershipLoss(t *testing.T) {
	t.Parallel()

	for _, cause := range []error{context.Canceled, application.ErrJobOwnershipLost} {
		var fixture identityOutcomeFixture

		fixture.result, fixture.granted = cause, true

		ctx, cancel := context.WithCancel(t.Context())

		if errors.Is(cause, context.Canceled) {
			fixture.cancel = cancel
		}

		err := fixture.outcomeExecutor(t).Execute(ctx, newExecutorFixture(t).lease)

		cancel()

		require.ErrorIs(t, err, cause)
		assert.Zero(t, fixture.failures+fixture.retries+fixture.unverified)
	}

	var fixture identityOutcomeFixture

	fixture.granted = true
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	err := fixture.outcomeExecutor(t).Execute(ctx, newExecutorFixture(t).lease)
	require.ErrorIs(t, err, context.Canceled)
	assert.Zero(t, fixture.executions+fixture.failures+fixture.retries+fixture.unverified)
}

func TestIdentityOutcomeCannotInventStorageSettlement(t *testing.T) {
	t.Parallel()

	storageErr := errIdentityOutcomePrivate
	for _, cause := range []error{
		outcomeProviderFailure(t, application.IdentityRejected, 0, false),
		outcomeProviderFailure(t, application.IdentityRetryable, 0, true),
		outcomeProviderFailure(t, application.IdentityUncertain, 0, false),
	} {
		for _, storage := range []error{nil, storageErr} {
			var fixture identityOutcomeFixture

			fixture.result, fixture.storageErr = cause, storage
			err := fixture.outcomeExecutor(t).Execute(t.Context(), newExecutorFixture(t).lease)
			require.Error(t, err)
			require.ErrorIs(t, err, cause)

			if storage != nil {
				require.ErrorIs(t, err, storage)
			} else {
				require.ErrorIs(t, err, application.ErrJobOwnershipLost)
			}

			assert.Equal(t, 1, fixture.failures+fixture.retries+fixture.unverified)
			assert.NotContains(t, fmt.Sprintf("%v / %#v", err, err), "private")
		}
	}
}

func TestIdentityOutcomeRejectsInvalidConfigurationAndLease(t *testing.T) {
	t.Parallel()

	var fixture identityOutcomeFixture

	good := application.IdentityOutcomeExecutorOptions{
		Executor: &fixture, Failures: &fixture, Unverified: &fixture, Retries: &fixture,
	}
	for _, change := range []func(*application.IdentityOutcomeExecutorOptions){
		func(options *application.IdentityOutcomeExecutorOptions) { options.Executor = nil },
		func(options *application.IdentityOutcomeExecutorOptions) { options.Failures = nil },
		func(options *application.IdentityOutcomeExecutorOptions) { options.Unverified = nil },
		func(options *application.IdentityOutcomeExecutorOptions) { options.Retries = nil },
	} {
		options := good
		change(&options)
		executor, err := application.NewIdentityOutcomeExecutor(options)
		require.Error(t, err)
		assert.Nil(t, executor)
	}

	executor := fixture.outcomeExecutor(t)
	require.Error(t, executor.Execute(t.Context(), jobs.Lease{}))
	snapshot := newExecutorFixture(t).lease.Snapshot()
	snapshot.Kind = jobs.Translate
	lease, err := jobs.NewLease(snapshot)
	require.NoError(t, err)
	require.Error(t, executor.Execute(t.Context(), lease))

	var absent *application.IdentityOutcomeExecutor

	require.Error(t, absent.Execute(t.Context(), lease))
	assert.Zero(t, fixture.executions)
}

func TestIdentityOutcomeDurableSettlementWinsConcurrentCancellation(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	var fixture identityOutcomeFixture

	fixture.cancel = cancel
	require.NoError(t, fixture.outcomeExecutor(t).Execute(ctx, newExecutorFixture(t).lease))
	assert.Equal(t, 1, fixture.executions)
	assert.Zero(t, fixture.failures+fixture.retries+fixture.unverified)
}
