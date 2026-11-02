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

var errPrivateExecutorFixture = errors.New("private provider traits")

func TestIdentityExecutorRefusesUnsafeProvisionPaths(t *testing.T) {
	t.Parallel()

	private := errPrivateExecutorFixture
	cases := []struct {
		name         string
		configure    func(*executorFixture)
		want         error
		creates      int
		applications int
	}{
		{"read failure", func(f *executorFixture) { f.readErr = private }, private, 0, 0},
		{"missing claim", func(f *executorFixture) { f.readFound = false }, application.ErrJobOwnershipLost, 0, 0},
		{"lookup failure", func(f *executorFixture) { f.findErr = private }, private, 0, 0},
		{"lost dispatch", func(f *executorFixture) { f.dispatched = false }, application.ErrJobOwnershipLost, 0, 0},
		{"dispatch failure", func(f *executorFixture) { f.dispatchErr = private }, private, 0, 0},
		{"create failure", func(f *executorFixture) { f.createErr = private }, private, 1, 0},
		{"unverified conflict", func(f *executorFixture) { f.createErr = application.ErrIdentityCommandConflict },
			application.ErrIdentityCommandConflict, 1, 0},
		{"result failure", func(f *executorFixture) { f.applyErr = private }, private, 1, 1},
		{"lost result", func(f *executorFixture) { f.applied = false }, application.ErrJobOwnershipLost, 1, 1},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			fixture := newExecutorFixture(t)
			test.configure(fixture)
			err := fixture.executor(t).Execute(t.Context(), fixture.lease)
			require.ErrorIs(t, err, test.want)
			assert.NotContains(t, fmt.Sprintf("%v / %#v", err, err), private.Error())
			assert.Equal(t, test.creates, fixture.creates)
			assert.Equal(t, test.applications, fixture.applications)
		})
	}
}

func TestIdentityExecutorVerifiesCreateConflict(t *testing.T) {
	t.Parallel()

	fixture := newExecutorFixture(t)
	fixture.createErr = application.ErrIdentityCommandConflict
	fixture.findResults = []bool{false, true}
	require.NoError(t, fixture.executor(t).Execute(t.Context(), fixture.lease))
	assert.Equal(t, 1, fixture.creates)
	assert.Equal(t, 2, fixture.finds)
	assert.Equal(t, 1, fixture.applications)
}

func TestIdentityExecutorRejectsCanceledWorkBeforeReading(t *testing.T) {
	t.Parallel()

	fixture := newExecutorFixture(t)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	err := fixture.executor(t).Execute(ctx, fixture.lease)
	require.ErrorIs(t, err, context.Canceled)
	require.ErrorIs(t, err, application.ErrIdentityExecutionUnavailable)
	assert.Zero(t, fixture.reads)
	assert.Zero(t, fixture.creates)
}

func TestIdentityExecutorRefusesUnsafeDeactivation(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name        string
		configure   func(*executorFixture)
		want        error
		effects     int
		completions int
	}{
		{"lost dispatch", func(f *executorFixture) { f.dispatched = false }, application.ErrJobOwnershipLost, 0, 0},
		{"dispatch error", func(f *executorFixture) { f.dispatchErr = errPrivateExecutorFixture },
			errPrivateExecutorFixture, 0, 0},
		{"provider error", func(f *executorFixture) { f.deactivateErr = errPrivateExecutorFixture },
			errPrivateExecutorFixture, 1, 0},
		{"missing target", func(f *executorFixture) { f.targetFound = false }, application.ErrIdentityTargetMissing, 1, 0},
		{"completion error", func(f *executorFixture) { f.completeErr = errPrivateExecutorFixture },
			errPrivateExecutorFixture, 1, 1},
		{"lost completion", func(f *executorFixture) { f.completed = false }, application.ErrJobOwnershipLost, 1, 1},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			fixture := newExecutorFixture(t)
			command, err := jobs.NewDeactivateIdentityCommand(fixture.remote)
			require.NoError(t, err)

			fixture.command = command
			snapshot := fixture.lease.Snapshot()
			snapshot.Kind = jobs.DeactivateIdentity
			fixture.lease, err = jobs.NewLease(snapshot)
			require.NoError(t, err)
			test.configure(fixture)
			err = fixture.executor(t).Execute(t.Context(), fixture.lease)
			require.ErrorIs(t, err, test.want)
			assert.Equal(t, test.effects, fixture.effects)
			assert.Equal(t, test.completions, fixture.completions)
			assert.Zero(t, fixture.applications)
		})
	}
}

func TestIdentityExecutorRejectsMissingConfigurationAndInvalidLease(t *testing.T) {
	t.Parallel()

	fixture := newExecutorFixture(t)
	executor := fixture.executor(t)
	require.Error(t, executor.Execute(t.Context(), jobs.Lease{}))
	assert.Zero(t, fixture.reads)

	var options application.IdentityExecutorOptions

	_, err := application.NewIdentityExecutor(options)
	require.Error(t, err)

	var zero application.IdentityExecutor

	require.Error(t, zero.Execute(t.Context(), fixture.lease))

	var absent *application.IdentityExecutor

	require.Error(t, absent.Execute(t.Context(), fixture.lease))
	assert.Zero(t, fixture.reads)
}

func TestIdentityExecutorReconcilesUncertainCreateWithoutRepeatingIt(t *testing.T) {
	t.Parallel()

	fixture := newExecutorFixture(t)
	failure, err := application.NewIdentityFailureError(application.IdentityFailureEvidence{
		Kind: application.IdentityUncertain, RetryAfter: 0, RetryAllowed: false,
	}, errPrivateExecutorFixture)
	require.NoError(t, err)

	fixture.createErr = failure
	fixture.findResults = []bool{false, true}
	require.NoError(t, fixture.executor(t).Execute(t.Context(), fixture.lease))
	assert.Equal(t, 1, fixture.creates)
	assert.Equal(t, 2, fixture.finds)
	assert.Equal(t, 1, fixture.applications)
}

func TestIdentityExecutorDoesNotResolveRejectedOrRateLimitedCreate(t *testing.T) {
	t.Parallel()

	for _, kind := range []application.IdentityFailureKind{
		application.IdentityRejected, application.IdentityRetryable,
	} {
		fixture := newExecutorFixture(t)
		failure, err := application.NewIdentityFailureError(application.IdentityFailureEvidence{
			Kind: kind, RetryAfter: 0, RetryAllowed: kind == application.IdentityRetryable,
		}, errPrivateExecutorFixture)
		require.NoError(t, err)

		fixture.createErr = failure
		fixture.findResults = []bool{false, true}
		require.ErrorIs(t, fixture.executor(t).Execute(t.Context(), fixture.lease), errPrivateExecutorFixture)
		assert.Equal(t, 1, fixture.finds)
		assert.Equal(t, 1, fixture.creates)
		assert.Zero(t, fixture.applications)
	}
}

func TestIdentityExecutorAbsentLookupDoesNotDisproveUncertainCreate(t *testing.T) {
	t.Parallel()

	fixture := newExecutorFixture(t)
	failure, err := application.NewIdentityFailureError(application.IdentityFailureEvidence{
		Kind: application.IdentityUncertain, RetryAfter: 0, RetryAllowed: false,
	}, errPrivateExecutorFixture)
	require.NoError(t, err)

	fixture.createErr = failure
	err = fixture.executor(t).Execute(t.Context(), fixture.lease)
	require.ErrorIs(t, err, errPrivateExecutorFixture)

	var original application.IdentityFailureError

	require.ErrorAs(t, err, &original)
	evidence, valid := original.Evidence()
	require.True(t, valid)
	assert.Equal(t, application.IdentityUncertain, evidence.Kind)
	assert.Equal(t, 2, fixture.finds)
	assert.Equal(t, 1, fixture.creates)
	assert.Zero(t, fixture.applications)
}
