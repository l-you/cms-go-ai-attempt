package application_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/jobs"
)

func TestIdentityOutcomeSettlesExplicitEvidence(t *testing.T) {
	t.Parallel()

	rejected := outcomeProviderFailure(t, application.IdentityRejected, 0, false)
	retry := outcomeProviderFailure(t, application.IdentityRetryable, 1501*time.Millisecond, true)
	invalidHint := outcomeProviderFailure(t, application.IdentityRetryable, 0, false)
	tooLong := outcomeProviderFailure(t, application.IdentityRetryable, jobs.MaximumRetryDelay+1, true)
	uncertain := outcomeProviderFailure(t, application.IdentityUncertain, 0, false)

	for _, test := range []struct {
		name       string
		result     error
		attempt    int32
		failures   int
		retries    int
		unverified int
	}{
		{"verified result", nil, 1, 0, 0, 0},
		{"provider rejection", rejected, 1, 1, 0, 0},
		{"eligible retry", retry, 1, 0, 1, 0},
		{"retry evidence pointer", &retry, 1, 0, 1, 0},
		{"invalid hint", invalidHint, 1, 1, 0, 0},
		{"unsupported horizon", tooLong, 1, 1, 0, 0},
		{"exhausted budget", retry, 5, 1, 0, 0},
		{"provider uncertainty", uncertain, 1, 0, 0, 1},
		{"foreign retry", foreignOutcomeFailure(application.IdentityRetryable, true), 1, 0, 0, 1},
		{"foreign invalid", foreignOutcomeFailure(99, false), 1, 0, 0, 1},
		{"unclassified port error", errIdentityOutcomePrivate, 1, 0, 0, 1},
		{"target absent", application.ErrIdentityTargetMissing, 1, 1, 0, 0},
		{"mapping conflict", application.ErrIdentityMappingConflict, 1, 1, 0, 0},
		{"wrapped retry", fmt.Errorf("private wrapper: %w", retry), 1, 0, 1, 0},
		{"unary join retry", errors.Join(nil, retry), 1, 0, 1, 0},
		{"wrapped multi-cause", fmt.Errorf("private lookup: %w", errors.Join(uncertain, retry)), 1, 0, 0, 1},
		{"joined create and lookup", errors.Join(uncertain, retry), 1, 0, 0, 1},
		{"reversed joined errors", errors.Join(retry, uncertain), 1, 0, 0, 1},
		{"untyped create and rate limited lookup", errors.Join(context.DeadlineExceeded, retry), 1, 0, 0, 1},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			var fixture identityOutcomeFixture

			fixture.granted, fixture.result = true, test.result
			snapshot := newExecutorFixture(t).lease.Snapshot()
			snapshot.Attempt = test.attempt
			lease, err := jobs.NewLease(snapshot)
			require.NoError(t, err)
			require.NoError(t, fixture.outcomeExecutor(t).Execute(t.Context(), lease))
			assert.Equal(t, 1, fixture.executions)
			assert.Equal(t, test.failures, fixture.failures)
			assert.Equal(t, test.retries, fixture.retries)
			assert.Equal(t, test.unverified, fixture.unverified)

			if test.failures > 0 {
				assert.Equal(t, jobs.KnownFailure, fixture.class)
			}

			if test.retries > 0 {
				assert.Equal(t, jobs.RetryPlanSnapshot{
					Attempt: test.attempt, DelayMS: 1501, ProviderMinimumMS: 1501,
				}, fixture.plan.Snapshot())
			}
		})
	}
}

func outcomeProviderFailure(
	t *testing.T, kind application.IdentityFailureKind, minimum time.Duration, eligible bool,
) application.IdentityFailureError {
	t.Helper()

	failure, err := application.NewIdentityFailureError(application.IdentityFailureEvidence{
		Kind: kind, RetryAfter: minimum, RetryAllowed: eligible,
	}, errIdentityOutcomePrivate)
	require.NoError(t, err)

	return failure
}
