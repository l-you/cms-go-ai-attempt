package application_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/jobs"
)

func TestIdentityRetryRequiresExplicitNoEffectEvidence(t *testing.T) {
	t.Parallel()

	lease := newExecutorFixture(t).lease
	for _, evidence := range []application.IdentityFailureEvidence{
		{Kind: 0, RetryAfter: 0, RetryAllowed: false},
		{Kind: application.IdentityRejected, RetryAfter: 0, RetryAllowed: false},
		{Kind: application.IdentityUncertain, RetryAfter: 0, RetryAllowed: false},
		{Kind: application.IdentityRetryable, RetryAfter: 0, RetryAllowed: false},
		{Kind: application.IdentityRetryable, RetryAfter: -1, RetryAllowed: true},
		{Kind: application.IdentityUncertain, RetryAfter: 0, RetryAllowed: true},
	} {
		plan, err := application.PlanIdentityRetry(lease, evidence)
		require.ErrorIs(t, err, application.ErrIdentityRetryIneligible)
		assert.False(t, plan.Valid())
	}

	evidence := application.IdentityFailureEvidence{
		Kind: application.IdentityRetryable, RetryAfter: 1500*time.Millisecond + time.Nanosecond, RetryAllowed: true,
	}

	for _, kind := range []jobs.Kind{jobs.ProvisionIdentity, jobs.DeactivateIdentity} {
		snapshot := lease.Snapshot()
		snapshot.Kind = kind
		supported, err := jobs.NewLease(snapshot)
		require.NoError(t, err)
		plan, err := application.PlanIdentityRetry(supported, evidence)
		require.NoError(t, err)
		assert.Equal(t, jobs.RetryPlanSnapshot{Attempt: 1, DelayMS: 1501, ProviderMinimumMS: 1501}, plan.Snapshot())
	}
}

func TestIdentityRetryRejectsWrongLeaseAndPreservesBounds(t *testing.T) {
	t.Parallel()

	evidence := application.IdentityFailureEvidence{Kind: application.IdentityRetryable, RetryAfter: 0, RetryAllowed: true}
	plan, err := application.PlanIdentityRetry(jobs.Lease{}, evidence)
	require.ErrorIs(t, err, application.ErrIdentityRetryIneligible)
	assert.False(t, plan.Valid())

	snapshot := newExecutorFixture(t).lease.Snapshot()
	snapshot.Kind = jobs.GenerateImage
	unsupported, err := jobs.NewLease(snapshot)
	require.NoError(t, err)
	plan, err = application.PlanIdentityRetry(unsupported, evidence)
	require.ErrorIs(t, err, application.ErrIdentityRetryIneligible)
	assert.False(t, plan.Valid())

	snapshot.Kind, snapshot.Attempt = jobs.ProvisionIdentity, jobs.AutomaticRetryLimit
	exhausted, err := jobs.NewLease(snapshot)
	require.NoError(t, err)
	plan, err = application.PlanIdentityRetry(exhausted, evidence)
	require.ErrorIs(t, err, jobs.ErrRetryBudgetExhausted)
	assert.False(t, plan.Valid())

	snapshot.Attempt = 1
	lease, err := jobs.NewLease(snapshot)
	require.NoError(t, err)

	evidence.RetryAfter = jobs.MaximumRetryDelay + time.Nanosecond
	plan, err = application.PlanIdentityRetry(lease, evidence)
	require.ErrorIs(t, err, jobs.ErrRetryDelayUnsupported)
	assert.False(t, plan.Valid())
}
