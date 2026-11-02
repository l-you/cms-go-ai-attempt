package jobs

import (
	"errors"
	"time"
)

const (
	// AutomaticRetryLimit counts all claims, including expired undispatched claims.
	AutomaticRetryLimit int32 = 5
	// MaximumRetryDelay is the supported scheduling horizon; larger provider hints are not shortened.
	MaximumRetryDelay = 24 * time.Hour
)

var (
	// ErrRetryBudgetExhausted denies another automatic attempt.
	ErrRetryBudgetExhausted = errors.New("automatic retry budget exhausted")
	// ErrRetryDelayUnsupported refuses negative or unrepresentable scheduling horizons.
	ErrRetryDelayUnsupported = errors.New("unsupported retry delay")
)

// RetryPlanSnapshot is copied bounded delay data, never provider retry authorization by itself.
type RetryPlanSnapshot struct {
	Attempt           int32
	DelayMS           int32
	ProviderMinimumMS int32
}

// RetryPlan bounds scheduling; the application must independently prove no-effect retry eligibility.
type RetryPlan struct{ snapshot RetryPlanSnapshot }

// NewRetryPlan uses 1/2/4/8 second backoff and rounds provider minima upward, never down.
func NewRetryPlan(attempt int32, minimum time.Duration) (RetryPlan, error) {
	if attempt < 1 || attempt >= AutomaticRetryLimit {
		return RetryPlan{}, ErrRetryBudgetExhausted
	}

	if minimum < 0 {
		return RetryPlan{}, ErrRetryDelayUnsupported
	}

	minimumMS64 := minimum.Milliseconds()
	if minimum%time.Millisecond != 0 {
		minimumMS64++
	}

	if minimumMS64 < 0 || minimumMS64 > int64(MaximumRetryDelay/time.Millisecond) {
		return RetryPlan{}, ErrRetryDelayUnsupported
	}

	minimumMS := int32(minimumMS64)

	backoffMS := int32(time.Second/time.Millisecond) << (attempt - 1)
	delayMS := max(backoffMS, minimumMS)

	return RetryPlan{snapshot: RetryPlanSnapshot{
		Attempt: attempt, DelayMS: delayMS, ProviderMinimumMS: minimumMS,
	}}, nil
}

// Valid rejects the zero value or inconsistent copied facts.
func (plan RetryPlan) Valid() bool {
	expected, err := NewRetryPlan(plan.snapshot.Attempt, time.Duration(plan.snapshot.ProviderMinimumMS)*time.Millisecond)

	return err == nil && expected.snapshot == plan.snapshot
}

// Snapshot returns copied facts.
func (plan RetryPlan) Snapshot() RetryPlanSnapshot { return plan.snapshot }
