package jobs_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/jobs"
)

func TestRetryPlanPreservesMinimumAndBoundsAttempts(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		attempt   int32
		minimum   time.Duration
		delayMS   int32
		minimumMS int32
	}{
		{1, 0, 1000, 0},
		{2, 0, 2000, 0},
		{3, 0, 4000, 0},
		{4, 0, 8000, 0},
		{1, 1500*time.Millisecond + time.Nanosecond, 1501, 1501},
		{4, time.Second, 8000, 1000},
		{1, 24 * time.Hour, 86400000, 86400000},
	} {
		plan, err := jobs.NewRetryPlan(test.attempt, test.minimum)
		require.NoError(t, err)
		assert.True(t, plan.Valid())
		assert.Equal(t, jobs.RetryPlanSnapshot{
			Attempt: test.attempt, DelayMS: test.delayMS, ProviderMinimumMS: test.minimumMS,
		}, plan.Snapshot())
	}

	for _, attempt := range []int32{-1, 0, 5, 2147483647} {
		plan, err := jobs.NewRetryPlan(attempt, 0)
		require.ErrorIs(t, err, jobs.ErrRetryBudgetExhausted)
		assert.False(t, plan.Valid())
	}

	for _, minimum := range []time.Duration{-1, 24*time.Hour + time.Nanosecond} {
		plan, err := jobs.NewRetryPlan(1, minimum)
		require.ErrorIs(t, err, jobs.ErrRetryDelayUnsupported)
		assert.False(t, plan.Valid())
	}
}
