package application_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/jobs"
)

type retentionBatchFunc func(context.Context, jobs.Lease) (int32, error)

func (batch retentionBatchFunc) PruneBatch(ctx context.Context, lease jobs.Lease) (int32, error) {
	return batch(ctx, lease)
}

func TestPostRetentionExecutorFinishesOnlyAfterAnEmptyBatch(t *testing.T) {
	t.Parallel()

	lease := pollFixtureLease(t, jobs.PrunePostAutosaves, 1)
	batches := []int32{100, 2, 0}
	next := 0
	executor, err := application.NewPostRetentionExecutor(retentionBatchFunc(
		func(_ context.Context, supplied jobs.Lease) (int32, error) {
			require.Equal(t, lease, supplied)
			require.Less(t, next, len(batches))
			removed := batches[next]
			next++

			return removed, nil
		}))
	require.NoError(t, err)
	require.NoError(t, executor.Execute(t.Context(), lease))
	require.Equal(t, len(batches), next)
}

func TestPostRetentionExecutorStopsOnOwnershipLoss(t *testing.T) {
	t.Parallel()

	lease := pollFixtureLease(t, jobs.PrunePostAutosaves, 1)
	failure := application.ErrJobOwnershipLost
	calls := 0
	executor, err := application.NewPostRetentionExecutor(retentionBatchFunc(
		func(_ context.Context, _ jobs.Lease) (int32, error) {
			calls++

			return 0, failure
		}))
	require.NoError(t, err)
	require.ErrorIs(t, executor.Execute(t.Context(), lease), failure)
	require.Equal(t, 1, calls)

	wrong := pollFixtureLease(t, jobs.ProvisionIdentity, 1)
	require.Error(t, executor.Execute(t.Context(), wrong))
	require.Equal(t, 1, calls)

	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	require.ErrorIs(t, executor.Execute(ctx, lease), context.Canceled)
	require.Equal(t, 1, calls)
}
